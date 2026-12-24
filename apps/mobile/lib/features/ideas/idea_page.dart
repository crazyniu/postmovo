import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../compose/compose_page.dart';
import '../compose/composer.dart';
import 'ideas_data.dart';

/// One note: write, add pictures, sort it, turn it into a post. Leaving saves it.
class IdeaPage extends ConsumerStatefulWidget {
  const IdeaPage({super.key, this.id});

  final String? id;

  @override
  ConsumerState<IdeaPage> createState() => _IdeaPageState();
}

class _IdeaPageState extends ConsumerState<IdeaPage> {
  final _title = TextEditingController(), _body = TextEditingController();
  final _media = <Attachment>[];
  Idea? _idea;
  Object? _error;
  String _group = '', _groupBefore = '', _before = '';
  bool _ready = false, _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      if (widget.id != null) {
        final board = await ref.read(ideasProvider.future);
        final idea = board.all.where((i) => i.id == widget.id).firstOrNull;
        if (idea == null) throw const ApiError(Trouble.gone);
        _idea = idea;
        _title.text = idea.title;
        _body.text = idea.body;
        _group = _groupBefore = board.groupOf(idea);
        _media.addAll([
          for (final id in idea.mediaIds) Attachment.saved(board.media[id] ?? {'id': id}),
        ]);
      }
      _before = _state;
      if (mounted) setState(() => _ready = true);
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  @override
  void dispose() {
    _title.dispose();
    _body.dispose();
    super.dispose();
  }

  String get _state =>
      [_title.text.trim(), _body.text.trim(), ..._media.map((m) => m.id)].join('\u0000');
  bool get _empty => _title.text.trim().isEmpty && _body.text.trim().isEmpty && _media.isEmpty;
  bool get _uploading => _media.any((m) => m.id == null && !m.failed);

  /// Sends the note when something changed. False when it did not work.
  Future<bool> _save() async {
    try {
      if (_state != _before && !_empty) {
        final workspace = await ref.read(workspaceProvider.future), api = ref.read(apiProvider);
        final body = Idea.input(
          workspace.id,
          old: _idea,
          title: _title.text.trim(),
          body: _body.text.trim(),
          mediaIds: [for (final m in _media) ?m.id],
        );
        _idea = Idea.of(
          await (_idea == null
              ? api.post('/scratchpad', body)
              : api.put('/scratchpad/${_idea!.id}', body)),
        );
        _before = _state;
      }
      if (_idea != null && _group != _groupBefore) {
        await placeIdea(ref, _idea!.id, _group);
        _groupBefore = _group;
      }
      ref.invalidate(ideasProvider);
      return true;
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
      return false;
    }
  }

  Future<void> _close() async {
    final t = context.t;
    if (_busy) return;
    if (_uploading) return say(context, t.stillUploading, bad: true);
    setState(() => _busy = true);
    final saved = !_ready || await _save();
    if (!mounted) return;
    setState(() => _busy = false);
    if (saved ||
        await confirm(context, title: t.notSavedTitle, text: t.leaveIdeaText, yes: t.leave)) {
      if (mounted) context.pop();
    }
  }

  Future<void> _write() async {
    if (_busy) return;
    if (_uploading) return say(context, context.t.stillUploading, bad: true);
    setState(() => _busy = true);
    final saved = await _save();
    if (!mounted) return;
    setState(() => _busy = false);
    final idea = _idea;
    if (!saved || idea == null) return;
    if (idea.postId != null) return context.pushReplacement('/post/${idea.postId}');
    final workspace = await ref.read(workspaceProvider.future), api = ref.read(apiProvider);
    if (!mounted) return;
    context.pushReplacement(
      '/compose',
      extra: ComposeStart(
        text: idea.body.isEmpty ? idea.title : idea.body,
        media: [
          for (final m in _media)
            if (m.id != null) {...?m.raw, 'id': m.id, 'mime_type': m.mime, 'url': '/media/${m.id}'},
        ],
        onCreated: (postId) => api.post('/scratchpad/drafts/$postId', {
          'workspace_id': workspace.id,
          'item_id': idea.id,
          'expected_revision': idea.revision,
        }),
      ),
    );
  }

  Future<void> _delete() async {
    final t = context.t, idea = _idea;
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
      ref.invalidate(ideasProvider);
      if (mounted) context.pop();
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    }
  }

  Future<void> _pick() async {
    try {
      final files = await ImagePicker().pickMultipleMedia();
      if (files.isEmpty || !mounted) return;
      final added = files.map(Attachment.local).toList();
      setState(() => _media.addAll(added));
      for (final item in added) {
        _send(item);
      }
    } on PlatformException {
      if (mounted) say(context, context.t.photosClosed, bad: true);
    }
  }

  Future<void> _send(Attachment item) async {
    final workspace = await ref.read(workspaceProvider.future);
    await item.send(ref.read(apiProvider), workspace.id, () => mounted ? setState(() {}) : null);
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
          onChanged: (_) => setState(() {}),
          style: style.on(c.ink),
          decoration: InputDecoration.collapsed(hintText: hint, hintStyle: style.on(c.ink3)),
        );
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (done, _) {
        if (!done) _close();
      },
      child: PmPage(
        bar: NavBar(
          close: true,
          title: widget.id == null ? t.newIdea : t.idea,
          onBack: _close,
          end: _idea == null ? null : RoundButton('trash-2', label: t.delete, onTap: _delete),
        ),
        foot: !ref.watch(canWriteProvider)
            ? null
            : BigButton(
                _idea?.postId == null ? t.turnIntoPost : t.openThePost,
                busy: _busy,
                onTap: !_ready || _empty ? null : _write,
              ),
        children: [
          if (!_ready)
            _error == null ? const Skeleton([32, 140, 112]) : TroubleBox(_error!, onRetry: _load)
          else ...[
            field(_title, t.ideaTitle, Ty.title, first: true),
            field(_body, t.ideaBody, Ty.body),
            Wrap(
              spacing: 10,
              runSpacing: 10,
              children: [
                for (final m in _media)
                  MediaTile(
                    m,
                    onRetry: () => _send(m),
                    onRemove: () => setState(() => _media.remove(m)),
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
                      onTap: () => setState(() => _group = g.id),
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
