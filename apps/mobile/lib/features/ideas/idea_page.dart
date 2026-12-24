import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/offline.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../compose/compose_page.dart';
import '../compose/composer.dart';
import '../compose/kept.dart';
import 'kept_idea.dart';
import 'speak_sheet.dart';

/// One note: write, add pictures, sort it, turn it into a post. Leaving saves it.
class IdeaPage extends ConsumerStatefulWidget {
  const IdeaPage({super.key, this.id});

  final String? id;

  @override
  ConsumerState<IdeaPage> createState() => _IdeaPageState();
}

class _IdeaPageState extends ConsumerState<IdeaPage> {
  final _title = TextEditingController(), _body = TextEditingController();
  late final Outbox _box = ref.read(outboxProvider.notifier);
  KeptIdea? _idea;
  Object? _error;
  Timer? _keepSoon;
  String _group = '', _groupBefore = '', _before = '';
  bool _busy = false;

  bool get _ready => _idea != null;
  List<Attachment> get _media => _idea?.media ?? const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final workspace = await ref.read(workspaceProvider.future), name = widget.id;
      final kept = name == null ? null : await _box.lend(name);
      final KeptIdea idea;
      if (kept != null) {
        idea = KeptIdea.of(kept);
        _group = _groupBefore = idea.group ?? '';
        // What waits here is news for the server.
        _before = '\u0000kept';
      } else {
        idea = KeptIdea(key: Outbox.newKey(), workspaceId: workspace.id);
        _box.open(idea.key);
        if (name != null) {
          final board = await ref.read(ideasProvider.future);
          final old = board.all.where((i) => i.id == (_box.sent[name] ?? name)).firstOrNull;
          if (old == null) throw const ApiError(Trouble.gone);
          idea
            ..old = old
            ..title = old.title
            ..body = old.body
            ..media.addAll([
              for (final id in old.mediaIds) Attachment.saved(board.media[id] ?? {'id': id}),
            ]);
          _group = _groupBefore = board.groupOf(old);
        }
      }
      if (!mounted) return unawaited(_box.close(idea.key));
      _title.text = idea.title;
      _body.text = idea.body;
      setState(() => _idea = idea);
      if (kept == null) _before = _state;
      for (final m in idea.media.where((m) => m.id == null)) {
        unawaited(_send(m));
      }
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  @override
  void dispose() {
    _keepSoon?.cancel();
    if (_idea case final KeptIdea idea) unawaited(_box.close(idea.key));
    _title.dispose();
    _body.dispose();
    super.dispose();
  }

  String get _state => [
    _title.text.trim(),
    _body.text.trim(),
    for (final m in _media) m.id ?? '${m.hashCode}',
  ].join('\u0000');
  bool get _empty => _title.text.trim().isEmpty && _body.text.trim().isEmpty && _media.isEmpty;
  bool get _uploading => _media.any((m) => m.pending);
  bool get _changed => _state != _before || _group != _groupBefore;

  void _fill() => _idea!
    ..title = _title.text.trim()
    ..body = _body.text.trim()
    ..group = _group == _groupBefore && _idea!.group == null ? null : _group;

  /// From the first letter on the phone has it, whatever happens to the app.
  void _touch() {
    setState(() {});
    _keepSoon?.cancel();
    _keepSoon = Timer(const Duration(milliseconds: 250), _keep);
  }

  Future<void> _keep() async {
    if (_empty) return _box.drop(_idea!.key);
    _fill();
    await _box.put(_idea!.key, _idea!.json);
  }

  /// Sends the note when something changed. The phone keeps what did not arrive.
  Future<ApiError?> _save() async {
    _keepSoon?.cancel();
    final idea = _idea!;
    if (_empty || !_changed) {
      await _box.drop(idea.key);
      return null;
    }
    _fill();
    try {
      if (ref.read(offlineProvider)) {
        await _box.put(idea.key, idea.json);
        return const ApiError(Trouble.offline);
      }
      if (!await idea.send(ref.read(apiProvider), _box)) return const ApiError(Trouble.offline);
      idea.group = null;
      _groupBefore = _group;
      _before = _state;
      ref.invalidate(ideasProvider);
      return null;
    } on ApiError catch (e) {
      return e;
    }
  }

  Future<void> _close() async {
    if (_busy) return;
    if (!_ready) return context.pop();
    setState(() => _busy = true);
    final trouble = await _save();
    if (!mounted) return;
    tellIdea(context, trouble);
    context.pop();
  }

  Future<void> _write() async {
    if (_busy) return;
    if (_uploading) return say(context, context.t.stillUploading, bad: true);
    setState(() => _busy = true);
    final trouble = await _save();
    if (!mounted) return;
    setState(() => _busy = false);
    if (trouble != null && !trouble.passing) return tellIdea(context, trouble);
    final idea = _idea!, old = trouble == null ? idea.old : null;
    if (old?.postId case final String post) return context.pushReplacement('/post/$post');
    context.pushReplacement(
      '/compose',
      extra: ComposeStart(
        text: idea.body.isEmpty ? idea.title : idea.body,
        media: [
          for (final m in _media)
            if (m.id != null) {...?m.raw, 'id': m.id, 'mime_type': m.mime, 'url': '/media/${m.id}'},
        ],
        idea: old == null
            ? null
            : {
                'workspace_id': idea.workspaceId,
                'item_id': old.id,
                'expected_revision': old.revision,
              },
      ),
    );
  }

  Future<void> _delete() async {
    final t = context.t, idea = _idea?.old;
    if (!await confirm(context, title: t.deleteIdeaTitle, text: t.deletePostText, yes: t.delete)) {
      return;
    }
    try {
      if (idea != null) {
        final workspace = await ref.read(workspaceProvider.future);
        await ref.read(apiProvider).delete('/scratchpad/${idea.id}', {
          'workspace_id': workspace.id,
          'expected_revision': idea.revision,
        });
      }
      _keepSoon?.cancel();
      await _box.drop(_idea!.key);
      ref.invalidate(ideasProvider);
      if (mounted) context.pop();
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    }
  }

  Future<void> _speak() async {
    final text = await speak(context, keep: context.t.addText);
    if (text == null || !mounted) return;
    if (_title.text.trim().isEmpty && _body.text.trim().isEmpty) {
      final (title, body) = splitIdea(text);
      _title.text = title;
      _body.text = body;
    } else {
      _body.text = [_body.text.trimRight(), text].where((s) => s.isNotEmpty).join('\n');
    }
    _touch();
  }

  Future<void> _pick() async {
    try {
      final files = await ImagePicker().pickMultipleMedia();
      if (files.isEmpty || !mounted) return;
      final added = [for (final f in files) Attachment.local(await _box.take(_idea!.key, f))];
      if (!mounted) return;
      _media.addAll(added);
      _touch();
      for (final item in added) {
        unawaited(_send(item));
      }
    } on PlatformException {
      if (mounted) say(context, context.t.photosClosed, bad: true);
    }
  }

  Future<void> _send(Attachment item) async {
    await item.send(
      ref.read(apiProvider),
      _idea!.workspaceId,
      () => mounted ? setState(() {}) : null,
    );
    if (mounted && item.id != null && _media.contains(item)) _touch();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, board = ref.watch(ideasProvider).value;
    Widget field(TextEditingController text, String hint, TextStyle style, {bool first = false}) =>
        TextField(
          controller: text,
          autofocus: first && widget.id == null,
          maxLines: null,
          minLines: first ? 1 : 5,
          textCapitalization: TextCapitalization.sentences,
          keyboardType: first ? TextInputType.text : TextInputType.multiline,
          textInputAction: first ? TextInputAction.next : TextInputAction.newline,
          onChanged: (_) => _touch(),
          style: style.on(c.ink),
          decoration: InputDecoration.collapsed(hintText: hint, hintStyle: style.on(c.ink3)),
        );
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (done, _) {
        if (!done) _close();
      },
      child: PmPage(
        show: _ready,
        bar: NavBar(
          close: true,
          title: widget.id == null ? t.newIdea : t.idea,
          onBack: _close,
          end: _idea?.old == null && widget.id == null
              ? null
              : RoundButton('trash-2', label: t.delete, onTap: _delete),
        ),
        foot: !ref.watch(canWriteProvider)
            ? null
            : BigButton(
                _idea?.old?.postId == null ? t.turnIntoPost : t.openThePost,
                busy: _busy,
                onTap: !_ready || _empty ? null : _write,
              ),
        children: [
          if (!_ready)
            _error == null ? const Skeleton([32, 140, 112]) : TroubleBox(_error!, onRetry: _load)
          else ...[
            field(_title, t.ideaTitle, Ty.title, first: true),
            field(_body, t.ideaBody, Ty.body),
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: SmallButton(t.speakIt, icon: 'mic', onTap: _speak),
            ),
            AnimatedSize(
              duration: context.calm
                  ? const Duration(milliseconds: 1)
                  : const Duration(milliseconds: 320),
              curve: Motion.glide,
              alignment: Alignment.topCenter,
              child: Wrap(
                spacing: 10,
                runSpacing: 10,
                children: [
                  for (final m in _media)
                    Rise.pop(
                      key: ObjectKey(m),
                      always: true,
                      child: MediaTile(
                        m,
                        onRetry: () => _send(m),
                        onRemove: () {
                          _media.remove(m);
                          _touch();
                        },
                      ),
                    ),
                  Press(
                    label: t.addPhotos,
                    onTap: _pick,
                    child: CustomPaint(
                      painter: DashedFrame(color: c.ink3.withValues(alpha: .5), radius: 20),
                      child: const SizedBox.square(
                        dimension: 112,
                        child: Center(child: PmIcon('plus', size: 22)),
                      ),
                    ),
                  ),
                ],
              ),
            ),
            if ((board?.groups.length ?? 0) > 1) ...[
              Text(t.ideaGroup, style: Ty.subS.on(c.ink2)),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  for (final g in board!.groups)
                    PmChip(
                      g.id.isEmpty ? t.unsorted : g.name,
                      on: _group == g.id,
                      onTap: () {
                        _group = g.id;
                        _touch();
                      },
                    ),
                ],
              ),
            ],
          ],
        ],
      ),
    );
  }
}
