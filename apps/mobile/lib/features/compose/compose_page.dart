import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/offline.dart';
import '../../core/session.dart';
import '../../core/words.dart' hide Words;
import '../../l10n/strings.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../plans/buy.dart';
import '../posts/post_card.dart';
import '../posts/posts_data.dart';
import 'channel_settings.dart';
import 'composer.dart';
import 'film.dart';
import 'help_sheet.dart';
import 'kept.dart';
import 'planned_page.dart';
import 'preview_page.dart';
import 'time_sheet.dart';
import 'versions_page.dart';
import 'video_page.dart';

/// Where a new post starts: at a free time, from a picture, from another post, from an idea.
class ComposeStart {
  const ComposeStart({
    this.at,
    this.files = const [],
    this.media = const [],
    this.text = '',
    this.copyOf,
    this.idea,
  });

  final DateTime? at;
  final List<XFile> files;
  final String text;
  final String? copyOf;

  /// Pictures that are on the server already.
  final List<Json> media;

  /// The idea it is made of, for the link back.
  final Json? idea;
}

class ComposePage extends ConsumerStatefulWidget {
  const ComposePage({super.key, this.id, this.start = const ComposeStart()});

  final String? id;
  final ComposeStart start;

  @override
  ConsumerState<ComposePage> createState() => _ComposePageState();
}

class _ComposePageState extends ConsumerState<ComposePage> {
  Composer? _post;
  Object? _error;

  /// Null shows the shared text, otherwise one channel's version.
  String? _tab;
  final _texts = <TextEditingController>[];
  final _own = TaggedText();
  final _focus = FocusNode();
  bool _busy = false;

  /// The part that was written last.
  int _partAt = 0;

  /// The part just added: the keyboard goes there.
  int? _fresh;

  @override
  void initState() {
    super.initState();
    _load();
  }

  late final Outbox _box = ref.read(outboxProvider.notifier);
  DateTime? _keptAt;
  bool _offline() => mounted && ref.read(offlineProvider);

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final workspace = await ref.read(workspaceProvider.future), start = widget.start;
      final box = _box, api = ref.read(apiProvider), name = widget.id;
      final kept = name == null ? null : await box.lend(name);
      final post = kept != null
          ? Composer.kept(api, kept, box, offline: _offline)
          : Composer(api, workspace.id, box: box, offline: _offline);
      box.open(post.key);
      if (kept != null) {
        _keptAt = kept.changedAt;
        post.check();
      } else if (name != null) {
        await post.open(box.sent[name] ?? name);
      } else if (start.copyOf != null) {
        post.copy(await post.api.get('/publications/${start.copyOf}'));
      } else {
        final channels = await ref.read(channelsProvider.future),
            only = ref.read(channelFilterProvider);
        final locked = await _locked();
        post.channels.addAll(
          channels
              .where((ch) => ch.active && !ch.signedOut && !locked.contains(ch.id))
              .where((ch) => only.isEmpty || only.contains(ch.id))
              .map((ch) => ch.id),
        );
        post
          ..first.text = start.text
          ..first.media.addAll(start.media.map(Attachment.saved))
          ..fromIdea = start.idea
          ..at = start.at;
        post.empty ? post.check() : post.touch();
      }
      if (!mounted) {
        post.dispose();
        await box.close(post.key);
        return;
      }
      for (final part in post.parts) {
        _texts.add(TaggedText(text: part.text));
      }
      setState(() => _post = post);
      if (post.theirs != null) unawaited(_versions());
      if (post.waiting || (kept != null && post.at == null)) post.retry();
      if (start.files.isNotEmpty) await post.attach(start.files);
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  /// Channels the plan does not cover: nothing goes out to them.
  Future<Set<String>> _locked() async {
    try {
      return (await ref.read(planProvider.future)).locked;
    } on ApiError {
      return const {};
    }
  }

  @override
  void dispose() {
    if (_post case final Composer post) {
      post.dispose();
      unawaited(_box.close(post.key));
    }
    for (final text in _texts) {
      text.dispose();
    }
    _own.dispose();
    _focus.dispose();
    super.dispose();
  }

  void _show(String? channelId) {
    setState(() => _tab = channelId);
    if (channelId != null) _own.text = _post!.textOf(channelId);
  }

  Future<void> _pick({bool camera = false}) async {
    final picker = ImagePicker();
    try {
      final files = camera
          ? [?await picker.pickImage(source: ImageSource.camera)]
          : await picker.pickMultipleMedia();
      if (files.isNotEmpty) {
        final post = _post!;
        await post.attach(files, to: post.parts[_partAt.clamp(0, post.parts.length - 1)]);
      }
    } on PlatformException {
      if (mounted) say(context, context.t.photosClosed, bad: true);
    }
  }

  void _goOn([int? at, Part? part]) {
    final post = _post!, i = at ?? post.parts.length;
    _texts.insert(i, TaggedText(text: part?.text ?? ''));
    _partAt = i;
    _fresh = part == null ? i : null;
    _tab = null;
    post.addPart(i, part);
  }

  void _dropPart(int i) {
    final post = _post!, text = _texts.removeAt(i), old = post.removePart(i);
    _partAt = _partAt.clamp(0, post.parts.length - 1);
    _fresh = null;
    WidgetsBinding.instance.addPostFrameCallback((_) => text.dispose());
    if (old.text.trim().isEmpty && old.media.isEmpty) return;
    say(
      context,
      context.t.partRemoved,
      action: context.t.undo,
      onAction: () {
        if (mounted) _goOn(i.clamp(1, _post!.parts.length), old);
      },
    );
  }

  Future<void> _close() async {
    final post = _post, t = context.t;
    FocusScope.of(context).unfocus();
    if (post != null && !post.empty && (post.changed || post.uploading)) {
      if (post.planned && post.wish == null && post.theirs == null) {
        final leave = await confirm(context, title: t.leaveTitle, text: t.leaveText, yes: t.leave);
        if (!leave || !mounted) return;
        await _box.drop(post.key);
        post.settle();
      } else if (post.theirs == null && post.wish == null && !post.uploading) {
        try {
          await post.store();
        } on ApiError catch (e) {
          // It stays on the phone, whatever the reason.
          if (!e.passing) post.refused ??= Composer.reasonOf(e);
        }
      }
      await post.keep();
      if (!mounted) return;
      if (_box.find(post.key) != null) say(context, t.keptHere);
    }
    if (!mounted) return;
    ref.invalidate(draftsProvider);
    postsChanged(ref);
    context.pop();
  }

  Future<void> _versions() async {
    final post = _post!;
    FocusScope.of(context).unfocus();
    final pick = await Navigator.of(context).push<Pick>(
      MaterialPageRoute(builder: (_) => VersionsPage(post, changedAt: _keptAt ?? DateTime.now())),
    );
    if (pick == null || !mounted) return;
    switch (pick) {
      case Pick.phone:
        post.rebase();
      case Pick.computer:
        post.adopt();
        for (final text in _texts) {
          text.dispose();
        }
        setState(() {
          _tab = null;
          _texts
            ..clear()
            ..addAll([for (final part in post.parts) TaggedText(text: part.text)]);
        });
      case Pick.both:
        post
          ..detach()
          ..touch();
        say(context, context.t.keptBoth);
    }
  }

  Future<void> _time() async {
    final post = _post!;
    FocusScope.of(context).unfocus();
    final choice = await pickTime(context, at: _planFor(post), channelIds: post.channels);
    if (choice == null || !mounted) return;
    if (choice.at != null) {
      setState(() => post.at = choice.at);
      if (post.planned) post.touch();
    }
    if (_blocked(post) == null) await _launch(choice.at);
  }

  DateTime? _planFor(Composer post) {
    final at = post.at;
    if (at != null && at.isAfter(DateTime.now())) return at;
    return ref.read(nextSlotsProvider(post.channels.join(','))).firstOrNull;
  }

  /// Why it cannot go out yet, in a few words; null when it can.
  String? _blocked(Composer post) {
    final t = context.t;
    if (post.empty) return t.needText;
    if (post.channels.isEmpty) return t.needChannel;
    if (post.uploading) return t.stillUploading;
    if (post.parts.any((p) => p.media.any((m) => m.failed))) return t.uploadFailed;
    return null;
  }

  Future<void> _launch(DateTime? at) async {
    final post = _post!, reason = _blocked(post);
    if (_busy) return;
    if (reason != null) return say(context, reason, bad: true);
    FocusScope.of(context).unfocus();
    setState(() => _busy = true);
    try {
      await withPlan(context, ref, () => post.launch(at));
      if (!mounted) return;
      postsChanged(ref);
      ref.invalidate(draftsProvider);
      if (at == null) {
        final mine = post.channels.where((id) => post.version(id).byPerson).firstOrNull;
        final router = GoRouter.of(context), id = post.id;
        router.pushReplacement('/post/$id');
        if (mine != null) unawaited(router.push('/ready/$id?channel=$mine'));
      } else {
        await Navigator.of(context).pushReplacement(
          PageRouteBuilder<void>(
            transitionDuration: const Duration(milliseconds: 350),
            pageBuilder: (_, _, _) => PlannedPage(post: Post.of(post.saved!), at: at),
            transitionsBuilder: (_, v, _, child) => FadeTransition(opacity: v, child: child),
          ),
        );
      }
    } on ApiError catch (e) {
      if (!mounted) return;
      if (e.trouble != Trouble.offline) return _refused(e);
      await post.remember(at);
      if (!mounted) return;
      say(
        context,
        at == null ? context.t.goesOutSoon : context.t.plansSoon(context.dayAndTime(at)),
      );
      context.pop();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _refused(ApiError e) {
    HapticFeedback.mediumImpact();
    if (_post!.theirs != null) return unawaited(_versions());
    if (_post!.refused == Composer.goneMark || _post!.refused == Composer.outMark) return;
    if (e.status == 402 && !e.linkOnX) {
      return say(
        context,
        troubleText(context, e),
        bad: true,
        action: context.t.seePlans,
        onAction: () => context.push('/plans'),
      );
    }
    say(context, e.status == 422 ? context.t.notReady : troubleText(context, e), bad: true);
    _post!.check();
  }

  @override
  Widget build(BuildContext context) {
    final post = _post;
    if (post == null) {
      return PmPage(
        bar: const NavBar(close: true),
        children: [
          _error == null ? const Skeleton([54, 38, 120, 112]) : TroubleBox(_error!, onRetry: _load),
        ],
      );
    }
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (done, _) {
        if (!done) _close();
      },
      child: ListenableBuilder(listenable: post, builder: (context, _) => _page(context, post)),
    );
  }

  Widget _page(BuildContext context, Composer post) {
    final c = context.c, t = context.t;
    final all = ref.watch(channelsProvider).value ?? const <Channel>[];
    final locked = ref.watch(planProvider).value?.locked ?? const <String>{};
    final chosen = [for (final id in post.channels) ...all.where((ch) => ch.id == id)];
    if (_tab != null && !post.channels.contains(_tab)) _tab = null;
    final tab = chosen.where((ch) => ch.id == _tab).firstOrNull;
    final keyboard = MediaQuery.viewInsetsOf(context).bottom > 0;
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 6, 16, 6),
              child: Row(
                spacing: 10,
                children: [
                  RoundButton('x', label: t.close, onTap: _close),
                  Expanded(child: _Saved(post)),
                  _PreviewButton(
                    onTap: post.empty || chosen.isEmpty
                        ? null
                        : () =>
                              Navigator.of(context)
                                  .push(risingRoute(PreviewPage(post, chosen, first: _tab))),
                  ),
                ],
              ),
            ),
            _ChannelRow(
              post: post,
              all: all,
              locked: locked,
              onTap: (ch) {
                if (ch.signedOut) {
                  context.push('/channels/${ch.id}/sign-in');
                } else if (locked.contains(ch.id) && !post.channels.contains(ch.id)) {
                  context.push('/plans');
                } else {
                  HapticFeedback.selectionClick();
                  post.toggle(ch.id);
                }
              },
            ),
            _Notice(post, onVersions: _versions, onTime: _time),
            Reveal(
              child: chosen.length > 1 || (chosen.length == 1 && _tab != null)
                  ? _Tabs(post: post, chosen: chosen, tab: _tab, onTab: _show)
                  : null,
            ),
            Expanded(
              child: AnimatedSwitcher(
                duration: Motion.tab,
                child: ListView(
                  key: ValueKey(_tab),
                  keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
                  padding: const EdgeInsets.fromLTRB(20, 12, 20, 20),
                  children: tab == null ? _shared(post, chosen) : _single(post, tab),
                ),
              ),
            ),
            _foot(post, chosen, keyboard, c, t),
          ],
        ),
      ),
    );
  }

  List<Widget> _shared(Composer post, List<Channel> chosen) {
    final c = context.c, t = context.t;
    final single = chosen.length == 1 ? chosen.first : null;
    return [
      for (final (i, part) in post.parts.indexed) ...[
        if (i > 0)
          Padding(
            padding: const EdgeInsets.only(top: 12, bottom: 4),
            child: Row(
              spacing: 8,
              children: [
                Text('${i + 1}', style: Ty.subS.on(c.ink3)),
                Expanded(child: Divider(height: 1, color: c.line)),
                Semantics(
                  container: true,
                  child: Press(
                    label: t.partRemove,
                    onTap: () => _dropPart(i),
                    child: SizedBox.square(
                      dimension: 44,
                      child: Center(child: PmIcon('x', size: 18, color: c.ink2)),
                    ),
                  ),
                ),
              ],
            ),
          ),
        _TextArea(
          key: ObjectKey(_texts[i]),
          controller: _texts[i],
          focus: i == 0 ? _focus : null,
          autofocus: i == _fresh || (i == 0 && part.text.isEmpty && widget.start.files.isEmpty),
          onTap: () => _partAt = i,
          hint: i == 0 ? t.writeHint : t.writeMore,
          onChanged: (text) {
            _partAt = i;
            part.text = text;
            post.touch();
          },
        ),
        const SizedBox(height: 16),
        _MediaRow(
          post: post,
          part: part,
          onAdd: i == 0 || part.media.isNotEmpty
              ? () {
                  _partAt = i;
                  _pick();
                }
              : null,
          onFilm: (film) => openFilm(context, post, film, chosen),
        ),
      ],
      Reveal(child: post.canGoOn ? _GoOn(onTap: _goOn) : null),
      _Issues(post: post, chosen: chosen, onOpen: chosen.length > 1 ? _show : null),
      if (single != null) ...[
        const SizedBox(height: 16),
        ChannelSettings(post: post, channel: single),
      ],
    ];
  }

  List<Widget> _single(Composer post, Channel channel) {
    final c = context.c, t = context.t, version = post.version(channel.id);
    final own = version.text != null, locked = post.parts.length > 1 || version.arranged;
    return [
      if (locked)
        Text(version.arranged ? t.arrangedOnComputer : t.partsShared, style: Ty.sub.on(c.ink3))
      else
        Row(
          children: [
            Expanded(
              child: Text(
                own ? t.ownTextFor(networkName(channel.platform)) : t.sharedText,
                style: Ty.subS.on(own ? c.brandText : c.ink3),
              ),
            ),
            if (own)
              Press(
                onTap: () {
                  version.text = null;
                  _own.text = post.textOf(channel.id);
                  post.touch();
                },
                child: Row(
                  spacing: 5,
                  children: [
                    PmIcon('undo-2', size: 14, color: c.ink2),
                    Text(t.useSharedText, style: Ty.subM.on(c.ink2)),
                  ],
                ),
              ),
          ],
        ),
      const SizedBox(height: 8),
      _TextArea(
        controller: _own,
        readOnly: locked,
        hint: t.writeHint,
        onChanged: (text) {
          version.text = text == post.first.text ? null : text;
          post.touch();
        },
      ),
      Reveal(
        child: !locked && post.canGoOn && (version.format?.endsWith('.thread') ?? false)
            ? _GoOn(onTap: _goOn)
            : null,
      ),
      _Issues(post: post, chosen: [channel]),
      const SizedBox(height: 16),
      ChannelSettings(post: post, channel: channel),
    ];
  }

  Widget _foot(Composer post, List<Channel> chosen, bool keyboard, Palette c, Strings t) {
    final at = _planFor(post), left = roomLeft(post, chosen, only: _tab);
    return Container(
      color: c.bg,
      padding: EdgeInsets.fromLTRB(
        16,
        8,
        16,
        keyboard ? 6 : MediaQuery.paddingOf(context).bottom + 12,
      ),
      child: Column(
        children: [
          Row(
            spacing: 10,
            children: [
              Expanded(
                child: Press(
                  onTap: _busy ? null : _time,
                  child: Container(
                    height: 48,
                    padding: const EdgeInsets.symmetric(horizontal: 16),
                    decoration: BoxDecoration(
                      color: c.card,
                      borderRadius: BorderRadius.circular(24),
                    ),
                    child: Row(
                      spacing: 8,
                      children: [
                        PmIcon('calendar-clock', size: 18, color: c.brandText),
                        Expanded(
                          child: Words(
                            at ?? 0,
                            child: Text(
                              at == null ? t.pickTime : context.dayAndTime(at),
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: Ty.subS.on(c.ink),
                            ),
                          ),
                        ),
                        PmIcon('chevron-down', size: 16, color: c.ink3),
                      ],
                    ),
                  ),
                ),
              ),
              Press(
                onTap: _busy ? null : () => at == null ? _time() : _launch(at),
                child: AnimatedOpacity(
                  duration: Motion.tab,
                  opacity: _blocked(post) == null ? 1 : .45,
                  child: Container(
                    height: 48,
                    alignment: Alignment.center,
                    constraints: const BoxConstraints(minWidth: 112),
                    padding: const EdgeInsets.symmetric(horizontal: 20),
                    decoration: BoxDecoration(
                      color: c.brand,
                      borderRadius: BorderRadius.circular(24),
                    ),
                    child: Swap(
                      child: _busy
                          ? const SizedBox.square(
                              key: ValueKey(true),
                              dimension: 18,
                              child: CircularProgressIndicator(
                                strokeWidth: 2.5,
                                color: Palette.onBrand,
                              ),
                            )
                          : Text(
                              post.planned ? t.save : t.schedule,
                              style: Ty.bodyS.on(Palette.onBrand),
                            ),
                    ),
                  ),
                ),
              ),
            ],
          ),
          Row(
            children: [
              for (final (icon, label, act) in <(String, String, VoidCallback)>[
                ('image', t.addPhotos, _pick),
                ('camera', t.takePhoto, () => _pick(camera: true)),
                if (ref.watch(writingHelpProvider).value ?? false)
                  ('sparkles', t.helpTitle, () => _help(chosen)),
                ('hash', t.addHashtag, () => _insert('#')),
              ])
                Press(
                  label: label,
                  onTap: act,
                  child: SizedBox(
                    width: 46,
                    height: 44,
                    child: Center(child: PmIcon(icon, size: 22, color: c.ink2)),
                  ),
                ),
              const Spacer(),
              if (left != null && !post.empty)
                Text(
                  left < 0 ? t.charsOver(-left) : t.charsLeft(left),
                  style: Ty.cap.on(left < 0 ? c.bad : c.ink3),
                ),
              const SizedBox(width: 4),
            ],
          ),
        ],
      ),
    );
  }

  Future<void> _help(List<Channel> chosen) async {
    final post = _post!, tab = chosen.where((ch) => ch.id == _tab).firstOrNull, t = context.t;
    if (tab != null && (post.parts.length > 1 || post.version(tab.id).arranged)) {
      return say(context, post.version(tab.id).arranged ? t.arrangedOnComputer : t.partsShared);
    }
    final i = _partAt.clamp(0, post.parts.length - 1);
    final field = tab == null ? _texts[i] : _own, before = field.text;
    if (before.trim().isEmpty) return say(context, t.needText, bad: true);
    FocusScope.of(context).unfocus();
    final taken = await showHelp(
      context,
      post: post,
      text: before,
      channels: tab == null
          ? [
              for (final ch in chosen)
                if (post.versions[ch.id]?.text == null) ch,
            ]
          : [tab],
      fit: post.parts.length == 1,
    );
    if (taken == null || !mounted) return;
    final one = taken['text'] ?? (chosen.length == 1 || tab != null ? taken.values.first : null);
    if (one != null) {
      void write(String text) {
        field.text = text;
        tab == null ? post.parts[i].text = text : post.version(tab.id).text = text;
        post.touch();
      }

      write(one);
      say(context, t.helpDone, action: t.undo, onAction: () => mounted ? write(before) : null);
    } else {
      taken.forEach((id, text) => post.version(id).text = text);
      post.touch();
      say(
        context,
        t.helpDoneEach,
        action: t.undo,
        onAction: () {
          if (!mounted) return;
          for (final id in taken.keys) {
            post.version(id).text = null;
          }
          if (taken.containsKey(_tab)) _own.text = post.textOf(_tab!);
          post.touch();
        },
      );
    }
  }

  void _insert(String sign) {
    final field = _tab == null ? _texts.first : _own, text = field.text;
    final at = field.selection.isValid ? field.selection.start : text.length;
    final gap = at > 0 && !RegExp(r'\s').hasMatch(text[at - 1]) ? ' ' : '';
    field.value = TextEditingValue(
      text: text.replaceRange(at, field.selection.isValid ? field.selection.end : at, '$gap$sign'),
      selection: TextSelection.collapsed(offset: at + gap.length + sign.length),
    );
    if (_tab == null) _focus.requestFocus();
  }
}

/// Colours hashtags, mentions and links while typing.
class TaggedText extends TextEditingController {
  TaggedText({super.text});

  static final _tag = RegExp(r'(?<=^|\s)[#@][\p{L}\p{N}_.\-]+|https?://\S+', unicode: true);

  @override
  TextSpan buildTextSpan({
    required BuildContext context,
    TextStyle? style,
    required bool withComposing,
  }) {
    final spans = <TextSpan>[];
    var from = 0;
    for (final m in _tag.allMatches(text)) {
      spans
        ..add(TextSpan(text: text.substring(from, m.start)))
        ..add(
          TextSpan(
            text: m[0],
            style: TextStyle(color: context.c.brandText),
          ),
        );
      from = m.end;
    }
    spans.add(TextSpan(text: text.substring(from)));
    return TextSpan(style: style, children: spans);
  }
}

/// The way to the next part of a thread.
class _GoOn extends StatelessWidget {
  const _GoOn({required this.onTap});

  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Align(
    alignment: AlignmentDirectional.centerStart,
    child: Semantics(
      container: true,
      child: Press(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 12),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            spacing: 6,
            children: [
              PmIcon('plus', size: 18, color: context.c.brandText),
              Text(context.t.partAdd, style: Ty.subS.on(context.c.brandText)),
            ],
          ),
        ),
      ),
    ),
  );
}

class _TextArea extends StatelessWidget {
  const _TextArea({
    super.key,
    required this.controller,
    required this.hint,
    required this.onChanged,
    this.focus,
    this.onTap,
    this.autofocus = false,
    this.readOnly = false,
  });

  final TextEditingController controller;
  final String hint;
  final ValueChanged<String> onChanged;
  final FocusNode? focus;
  final VoidCallback? onTap;
  final bool autofocus, readOnly;

  @override
  Widget build(BuildContext context) => TextField(
    controller: controller,
    focusNode: focus,
    onTap: onTap,
    autofocus: autofocus,
    readOnly: readOnly,
    maxLines: null,
    minLines: 3,
    textCapitalization: TextCapitalization.sentences,
    keyboardType: TextInputType.multiline,
    onChanged: onChanged,
    style: Ty.body.on(context.c.ink),
    decoration: InputDecoration.collapsed(hintText: hint, hintStyle: Ty.body.on(context.c.ink3)),
  );
}

class _Saved extends StatelessWidget {
  const _Saved(this.post);

  final Composer post;

  @override
  Widget build(BuildContext context) {
    final t = context.t, bad = post.state == SaveState.failed && post.theirs == null;
    final words = switch (post.state) {
      SaveState.fresh => '',
      _ when post.theirs != null || post.state == SaveState.kept => t.onThisPhone,
      SaveState.failed => t.notSaved,
      SaveState.saved => t.saved,
      _ when post.planned => t.notSavedYet,
      _ when post.empty => '',
      _ => t.saving,
    };
    return Words(words, child: Text(words, style: Ty.cap.on(bad ? context.c.bad : context.c.ink3)));
  }
}

/// What happened to the post while nobody looked, and the way on.
class _Notice extends StatelessWidget {
  const _Notice(this.post, {required this.onVersions, required this.onTime});

  final Composer post;
  final VoidCallback onVersions, onTime;

  @override
  Widget build(BuildContext context) {
    final t = context.t, c = context.c;
    final (String text, String? act, VoidCallback? onTap) = switch (post) {
      Composer(theirs: final Json _) => (t.changedTwice, t.pickOne, onVersions),
      Composer(late: final DateTime at) => (
        t.planPassed(context.dayAndTime(at)),
        t.pickTime,
        onTime,
      ),
      Composer(refused: Composer.goneMark) => (t.deletedElsewhere, null, null),
      Composer(refused: Composer.outMark) => (t.wentOutElsewhere, null, null),
      Composer(refused: Composer.linkMark) => (t.xLinkCosts, null, null),
      Composer(refused: final String why) when why.isNotEmpty => (
        why,
        t.seePlans,
        () => context.push('/plans'),
      ),
      Composer(wish: final Wish wish) => (
        wish.at == null ? t.goesOutSoon : t.plansSoon(context.dayAndTime(wish.at!)),
        null,
        null,
      ),
      _ => ('', null, null),
    };
    return Reveal(
      child: text.isEmpty
          ? null
          : Padding(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 6),
              child: Press(
                onTap: onTap,
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
                  decoration: BoxDecoration(
                    color: c.warnSoft,
                    borderRadius: BorderRadius.circular(Radii.m),
                  ),
                  child: Row(
                    spacing: 10,
                    children: [
                      Expanded(child: Text(text, style: Ty.subM.on(c.warn))),
                      if (act != null) Text(act, style: Ty.subS.on(c.warn)),
                      if (act != null) PmIcon('chevron-right', size: 16, color: c.warn, flip: true),
                    ],
                  ),
                ),
              ),
            ),
    );
  }
}

class _PreviewButton extends StatelessWidget {
  const _PreviewButton({required this.onTap});

  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Press(
    onTap: onTap,
    child: Opacity(
      opacity: onTap == null ? .5 : 1,
      child: Container(
        height: 44,
        padding: const EdgeInsets.symmetric(horizontal: 16),
        decoration: BoxDecoration(
          color: context.c.card,
          borderRadius: BorderRadius.circular(22),
          boxShadow: context.c.dark ? null : Shadows.card,
        ),
        child: Row(
          spacing: 8,
          children: [
            const PmIcon('eye', size: 18),
            Text(context.t.preview, style: Ty.subS.on(context.c.ink)),
          ],
        ),
      ),
    ),
  );
}

/// Every channel of the workspace; a tap takes it in or out.
class _ChannelRow extends StatelessWidget {
  const _ChannelRow({
    required this.post,
    required this.all,
    required this.locked,
    required this.onTap,
  });

  final Composer post;
  final List<Channel> all;
  final Set<String> locked;
  final ValueChanged<Channel> onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return SizedBox(
      height: 66,
      child: ListView(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 5),
        children: [
          for (final (i, ch) in all.indexed)
            Padding(
              padding: const EdgeInsetsDirectional.only(end: 10),
              child: Rise.pop(
                order: i,
                child: Semantics(
                  selected: post.channels.contains(ch.id),
                  child: Press(
                    label: '${ch.name}, ${networkName(ch.platform)}',
                    onTap: () => onTap(ch),
                    child: () {
                      final on = post.channels.contains(ch.id);
                      final trouble =
                          on &&
                          !post.version(ch.id).byPerson &&
                          (post.fits[ch.id]?.errors.isNotEmpty ?? false) &&
                          !post.empty;
                      return AnimatedContainer(
                        duration: Motion.tab,
                        width: 56,
                        height: 56,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          border: Border.all(
                            color: trouble ? c.bad : (on ? c.brand : c.brand.withValues(alpha: 0)),
                            width: 2.5,
                          ),
                        ),
                        child: AnimatedScale(
                          scale: on || context.calm ? 1 : .88,
                          duration: const Duration(milliseconds: 320),
                          curve: Motion.spring,
                          child: Stack(
                            alignment: Alignment.center,
                            children: [
                              AnimatedOpacity(
                                duration: Motion.tab,
                                opacity: on ? 1 : .42,
                                child: Avatar(
                                  url: ch.avatar,
                                  name: ch.name,
                                  platform: ch.platform,
                                  size: 44,
                                  ring: c.bg,
                                ),
                              ),
                              if (locked.contains(ch.id)) PmIcon('lock', size: 18, color: c.ink),
                            ],
                          ),
                        ),
                      );
                    }(),
                  ),
                ),
              ),
            ),
          Press(
            label: context.t.addChannel,
            onTap: () => context.push('/channels/add'),
            child: SizedBox(
              width: 56,
              child: Center(
                child: CustomPaint(
                  painter: DashedFrame(
                    color: c.ink3.withValues(alpha: .6),
                    radius: 22,
                    dash: 4,
                    gap: 4,
                  ),
                  child: SizedBox.square(
                    dimension: 44,
                    child: Center(child: PmIcon('plus', size: 18, color: c.ink2)),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// "Everywhere" and one chip per channel; the chosen one shows its name.
class _Tabs extends StatelessWidget {
  const _Tabs({required this.post, required this.chosen, required this.tab, required this.onTab});

  final Composer post;
  final List<Channel> chosen;
  final String? tab;
  final ValueChanged<String?> onTab;

  @override
  Widget build(BuildContext context) => SizedBox(
    height: 46,
    child: ListView(
      scrollDirection: Axis.horizontal,
      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 4),
      children: [
        PmChip(context.t.everywhere, on: tab == null, onTap: () => onTab(null)),
        for (final ch in chosen)
          _InView(
            on: tab == ch.id,
            child: Padding(
              padding: const EdgeInsetsDirectional.only(start: 8),
              child: Stack(
                clipBehavior: Clip.none,
                children: [
                  PmChip(
                    networkName(ch.platform),
                    on: tab == ch.id,
                    mark: ch.platform,
                    iconOnly: tab != ch.id,
                    onTap: () => onTab(ch.id),
                  ),
                  if (post.versions[ch.id]?.text != null && tab != ch.id)
                    PositionedDirectional(
                      end: 1,
                      top: 1,
                      child: Container(
                        width: 9,
                        height: 9,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: context.c.brand,
                          border: Border.all(color: context.c.bg, width: 1.5),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
      ],
    ),
  );
}

/// Rolls the row until the chosen chip can be read.
class _InView extends StatefulWidget {
  const _InView({required this.on, required this.child});

  final bool on;
  final Widget child;

  @override
  State<_InView> createState() => _InViewState();
}

class _InViewState extends State<_InView> {
  @override
  void didUpdateWidget(_InView old) {
    super.didUpdateWidget(old);
    if (!widget.on || old.on) return;
    // After the chip has grown to its name.
    Future.delayed(Motion.tab, () {
      if (mounted) {
        Scrollable.ensureVisible(
          context,
          alignment: .5,
          duration: Motion.push,
          curve: Motion.settle,
        );
      }
    });
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

class _MediaRow extends StatelessWidget {
  const _MediaRow({
    required this.post,
    required this.part,
    required this.onAdd,
    required this.onFilm,
  });

  final Composer post;
  final Part part;
  final VoidCallback? onAdd;
  final ValueChanged<Attachment> onFilm;

  @override
  Widget build(BuildContext context) {
    if (part.media.isEmpty && onAdd == null) return const SizedBox();
    final add = onAdd == null
        ? null
        : Press(
            label: context.t.addPhotos,
            onTap: onAdd,
            child: CustomPaint(
              painter: DashedFrame(color: context.c.ink3.withValues(alpha: .5), radius: 20),
              child: const SizedBox.square(
                dimension: 112,
                child: Center(child: PmIcon('plus', size: 22)),
              ),
            ),
          );
    if (part.media.isEmpty) return Align(alignment: AlignmentDirectional.centerStart, child: add);
    return SizedBox(
      height: 112,
      child: ReorderableListView(
        scrollDirection: Axis.horizontal,
        clipBehavior: Clip.none,
        proxyDecorator: (child, _, lift) => ScaleTransition(
          scale: Tween(begin: 1.0, end: 1.05).animate(lift),
          child: Material(color: const Color(0x00000000), child: child),
        ),
        onReorderStart: (_) => HapticFeedback.mediumImpact(),
        onReorderItem: (from, to) => post.reorder(part, from, to),
        footer: add,
        children: [
          for (final m in part.media)
            Padding(
              key: ObjectKey(m),
              padding: const EdgeInsetsDirectional.only(end: 10),
              child: Rise.pop(
                always: true,
                child: MediaTile(
                  m,
                  onChanged: post.touch,
                  onOpen: m.isVideo ? () => onFilm(m) : null,
                  onRetry: () => post.upload(m),
                  onRemove: () => post.remove(m),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

void openFilm(BuildContext context, Composer post, Attachment film, List<Channel> channels) {
  FocusScope.of(context).unfocus();
  Navigator.of(context)
      .push(MaterialPageRoute<void>(builder: (_) => VideoPage(post, film, channels: channels)));
}

/// Words for people who do not see the picture.
void describe(BuildContext context, Attachment item, VoidCallback onChanged) {
  final field = TextEditingController(text: item.alt);
  showSheet<void>(context, (sheet) {
    final t = context.t;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(
          item.isVideo ? t.altFilmTitle : t.altTitle,
          sub: item.isVideo ? t.altFilmText : t.altText,
        ),
        Field(label: t.altLabel, controller: field, autofocus: true),
        const SizedBox(height: 14),
        BigButton(
          t.done,
          onTap: () {
            item.alt = field.text.trim();
            onChanged();
            Navigator.of(sheet).pop();
          },
        ),
      ],
    );
  });
}

/// A picture or a film's cover, from the phone or from the server.
class AttachmentCover extends StatelessWidget {
  const AttachmentCover(this.item, {super.key, required this.size, required this.radius});

  final Attachment item;
  final double size, radius;

  @override
  Widget build(BuildContext context) {
    final photo = item.photo, saved = item.media;
    if (photo != null) return AttachmentCover(photo, size: size, radius: radius);
    if (saved != null) return Cover(saved, size: size, radius: radius);
    return ClipRRect(
      borderRadius: BorderRadius.circular(radius),
      child: item.isVideo
          ? FilmStill(item.file!, at: item.cover ?? 0, size: size)
          : LocalPicture(item.file!, size: size),
    );
  }
}

/// The cover of a film that lies on the phone.
class FilmStill extends StatefulWidget {
  const FilmStill(this.file, {super.key, required this.at, this.size});

  final XFile file;
  final int at;

  /// Null fills the place it is given.
  final double? size;

  @override
  State<FilmStill> createState() => _FilmStillState();
}

class _FilmStillState extends State<FilmStill> {
  Uint8List? _still;

  @override
  void initState() {
    super.initState();
    _read();
  }

  @override
  void didUpdateWidget(FilmStill old) {
    super.didUpdateWidget(old);
    if (old.at != widget.at || old.file.path != widget.file.path) _read();
  }

  /// A film the phone cannot read keeps the plain sign.
  Future<void> _read() async {
    final asked = widget;
    final still = await Film.frame(
      Film.of(asked.file.path),
      at: asked.at,
      size: asked.size == null ? 1280 : 480,
    );
    final now = mounted && asked.at == widget.at && asked.file.path == widget.file.path;
    if (now) setState(() => _still = still);
  }

  @override
  Widget build(BuildContext context) {
    final still = _still;
    return Container(
      width: widget.size,
      height: widget.size,
      color: context.c.fill,
      child: Stack(
        fit: StackFit.expand,
        children: [
          if (still != null) Image.memory(still, fit: BoxFit.cover, gaplessPlayback: true),
          Center(
            child: PmIcon(
              'play',
              size: (widget.size ?? 148) * .27,
              color: still == null ? context.c.ink2 : const Color(0xFFFFFFFF),
            ),
          ),
        ],
      ),
    );
  }
}

class MediaTile extends StatelessWidget {
  const MediaTile(
    this.item, {
    super.key,
    required this.onRetry,
    required this.onRemove,
    this.onChanged,
    this.onOpen,
    this.size = 112,
  });

  final Attachment item;
  final VoidCallback onRetry, onRemove;

  /// After the description changed. Null where pictures have none.
  final VoidCallback? onChanged;

  /// Instead of the description: a film has a page of its own.
  final VoidCallback? onOpen;
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = context.t;
    return SizedBox.square(
      dimension: size,
      child: Stack(
        fit: StackFit.expand,
        children: [
          Press(
            label: item.alt.isNotEmpty ? item.alt : (item.isVideo ? t.film : t.altTitle),
            onTap: item.failed || item.waiting
                ? onRetry
                : (onChanged == null ? null : onOpen ?? () => describe(context, item, onChanged!)),
            child: AttachmentCover(item, size: size, radius: 20),
          ),
          // It clears up when the picture has arrived.
          AnimatedSwitcher(
            duration: Motion.push,
            layoutBuilder: (now, before) =>
                Stack(fit: StackFit.expand, children: [...before, ?now]),
            child: item.id != null
                ? const SizedBox()
                : IgnorePointer(
                    child: Container(
                      alignment: Alignment.center,
                      decoration: BoxDecoration(
                        color: const Color(0x73120A26),
                        borderRadius: BorderRadius.circular(20),
                      ),
                      child: item.failed || item.waiting
                          ? Column(
                              mainAxisSize: MainAxisSize.min,
                              spacing: 4,
                              children: [
                                PmIcon(
                                  item.failed ? 'refresh-cw' : 'smartphone',
                                  size: 20,
                                  color: const Color(0xFFFFFFFF),
                                ),
                                Text(
                                  item.failed ? t.tryAgain : t.waits,
                                  style: Ty.capS.on(const Color(0xFFFFFFFF)),
                                ),
                              ],
                            )
                          : SizedBox.square(
                              dimension: 34,
                              child: CircularProgressIndicator(
                                value: item.progress > .02 && item.progress < 1
                                    ? item.progress
                                    : null,
                                strokeWidth: 3,
                                color: const Color(0xFFFFFFFF),
                                backgroundColor: const Color(0x40FFFFFF),
                              ),
                            ),
                    ),
                  ),
          ),
          if (item.alt.isNotEmpty)
            PositionedDirectional(
              start: 7,
              bottom: 7,
              child: IgnorePointer(
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                  decoration: BoxDecoration(
                    color: const Color(0x99120A26),
                    borderRadius: BorderRadius.circular(7),
                  ),
                  child: Text('ALT', style: Ty.tiny.on(const Color(0xFFFFFFFF))),
                ),
              ),
            ),
          PositionedDirectional(
            end: 0,
            top: 0,
            child: Press(
              label: t.removePhoto,
              onTap: onRemove,
              child: SizedBox.square(
                dimension: 40,
                child: Center(
                  child: Container(
                    width: 26,
                    height: 26,
                    alignment: Alignment.center,
                    decoration: const BoxDecoration(
                      shape: BoxShape.circle,
                      color: Color(0xA6120A26),
                    ),
                    child: const PmIcon('x', size: 14, color: Color(0xFFFFFFFF)),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// What keeps the post from going out, channel by channel, and what is only worth knowing.
class _Issues extends ConsumerWidget {
  const _Issues({required this.post, required this.chosen, this.onOpen});

  final Composer post;
  final List<Channel> chosen;
  final ValueChanged<String>? onOpen;

  static String _message(Json issue) =>
      (issue['fallback_message'] ?? issue['message']) as String? ?? '';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c;
    final words = ref.watch(wordsProvider(Localizations.localeOf(context).languageCode)).value;
    final rows = <(Channel, Json)>[
      if (!post.empty)
        for (final ch in chosen)
          if (!post.version(ch.id).byPerson)
            for (final issue in post.fits[ch.id]?.errors ?? const <Json>[]) (ch, issue),
    ];
    return Reveal(
      child: rows.isEmpty
          ? null
          : Container(
              margin: const EdgeInsets.only(top: 16),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
              decoration: BoxDecoration(
                color: c.warnSoft,
                borderRadius: BorderRadius.circular(Radii.m),
              ),
              child: Column(
                children: [
                  for (final (ch, issue) in rows.take(4))
                    Press(
                      onTap: onOpen == null ? null : () => onOpen!(ch.id),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(vertical: 8),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          spacing: 10,
                          children: [
                            NetworkMark(ch.platform, size: 20),
                            Expanded(
                              child: Text(
                                words?.call(_message(issue)) ?? _message(issue),
                                style: Ty.sub.on(c.warn),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                ],
              ),
            ),
    );
  }
}
