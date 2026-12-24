import 'dart:async';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/phone.dart';
import '../../core/session.dart';
import '../../l10n/strings.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import '../posts/post_page.dart';
import '../posts/posts_data.dart';

enum _Kept { nothing, running, done, failed }

/// The person's turn: the text is copied, the pictures lie in the phone, the network is one tap
/// away. Back here it asks once whether the post is out, since no network would tell.
class ReadyPage extends ConsumerStatefulWidget {
  const ReadyPage(this.id, {super.key, this.channelId});

  final String id;
  final String? channelId;

  @override
  ConsumerState<ReadyPage> createState() => _ReadyPageState();
}

class _ReadyPageState extends ConsumerState<ReadyPage> with WidgetsBindingObserver {
  _Kept _kept = _Kept.nothing;
  List<File> _files = const [];
  bool _prepared = false, _left = false, _asking = false, _busy = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state != AppLifecycleState.resumed || !_left) return;
    _left = false;
    final post = ref.read(postProvider(widget.id)).value, outlet = post == null ? null : _of(post);
    if (outlet != null && outlet.waitsForPerson) _ask(outlet);
  }

  Outlet? _of(Post post) => widget.channelId == null
      ? post.due ?? post.turns.firstOrNull ?? post.outlets.firstOrNull
      : post.outlets.where((o) => o.channelId == widget.channelId).firstOrNull;

  static String _text(Post post, Outlet o) => o.body.isNotEmpty ? o.body : post.text;
  static List<Media> _media(Post post, Outlet o) => o.media.isNotEmpty ? o.media : post.media;

  /// Runs once, when the post is there.
  Future<void> _prepare(Post post, Outlet o) async {
    if (_prepared) return;
    _prepared = true;
    unawaited(_copy(post, o));
    await _keep(_media(post, o));
  }

  Future<void> _copy(Post post, Outlet o) => Clipboard.setData(ClipboardData(text: _text(post, o)));

  Future<void> _keep(List<Media> media) async {
    if (media.isEmpty) return;
    setState(() => _kept = _Kept.running);
    var all = true;
    try {
      final folder = Directory('${(await getTemporaryDirectory()).path}/ready');
      await folder.create(recursive: true);
      final token = ref.read(sessionProvider).token, files = <File>[];
      // The last one saved is the first in the camera roll.
      for (final m in media.reversed) {
        final file = File('${folder.path}/${m.id}.${_ending(m.mime)}');
        await Dio().download(
          m.url,
          file.path,
          options: Options(headers: mediaHeaders(m.url, token)),
        );
        files.insert(0, file);
        all =
            await Phone.keep(
              file.path,
              name: 'PostMovo ${m.id.characters.take(8)}',
              mime: m.mime,
            ) &&
            all;
      }
      _files = files;
    } on Exception {
      all = false;
    }
    if (mounted) setState(() => _kept = all ? _Kept.done : _Kept.failed);
  }

  static String _ending(String mime) => switch (mime) {
    'image/jpeg' => 'jpg',
    'video/quicktime' => 'mov',
    _ => mime.split('/').last,
  };

  Future<void> _share(Post post, Outlet o) async {
    if (_files.length < _media(post, o).length) {
      await _keep(_media(post, o));
      if (_kept == _Kept.done || !mounted) return;
    }
    if (_files.isEmpty) return;
    _left = true;
    await SharePlus.instance.share(ShareParams(files: [for (final f in _files) XFile(f.path)]));
  }

  Future<void> _open(Outlet o) async {
    _left = true;
    await Phone.openNetwork(o.platform);
  }

  Future<void> _later(Post post, Outlet o) async {
    await _send(post, o, 'remind-later', {'minutes': 30}, (t) {
      return t.remindedLater(context.clock(DateTime.now().add(const Duration(minutes: 30))));
    });
  }

  Future<bool> _send(
    Post post,
    Outlet o,
    String act,
    Json body,
    String Function(Strings t) words,
  ) async {
    if (_busy) return false;
    setState(() => _busy = true);
    final t = context.t;
    try {
      await ref
          .read(apiProvider)
          .post('/publications/${post.id}/channels/${o.channelId}/$act', body);
      postsChanged(ref);
      ref.invalidate(postProvider(widget.id));
      if (!mounted) return true;
      say(context, words(t));
      // Another channel of the same post may wait too.
      final now = DateTime.now();
      final next = post.turns
          .where((x) => x.channelId != o.channelId && !(post.timeOf(x) ?? now).isAfter(now))
          .firstOrNull;
      act == 'posted' && next != null
          ? context.pushReplacement('/ready/${post.id}?channel=${next.channelId}')
          : context.pop();
      return true;
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
      return false;
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _ask(Outlet o) async {
    if (_asking) return;
    _asking = true;
    final link = await showSheet<String>(context, (_) => _LiveSheet(networkName(o.platform)));
    _asking = false;
    final post = ref.read(postProvider(widget.id)).value;
    if (link == null || post == null || !mounted) return;
    HapticFeedback.mediumImpact();
    await _send(post, o, 'posted', {
      if (link.isNotEmpty) 'url': link,
    }, (t) => t.markedLive(networkName(o.platform)));
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, answer = ref.watch(postProvider(widget.id)), post = answer.value;
    final bar = NavBar(title: t.yourTurn, close: true);
    if (post == null) {
      return PmPage(
        bar: bar,
        children: [
          answer.hasError
              ? TroubleBox(answer.error!, onRetry: () => ref.invalidate(postProvider(widget.id)))
              : const Skeleton([106, 190]),
        ],
      );
    }
    final o = _of(post), network = networkName(o?.platform ?? '');
    if (o == null || !o.waitsForPerson) {
      return PmPage(
        bar: bar,
        foot: BigButton(t.done, onTap: () => context.pop()),
        children: [
          EmptyBox(
            icon: 'circle-check',
            title: o?.isLive ?? false ? t.alreadyLive : t.notYours,
            text: o?.isLive ?? false ? t.alreadyLiveText(network) : t.notYoursText,
          ),
        ],
      );
    }
    unawaited(Future.microtask(() => mounted ? _prepare(post, o) : null));
    final media = _media(post, o), text = _text(post, o);
    return PmPage(
      bar: bar,
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 8,
        children: [
          if (Phone.knows(o.platform))
            BigButton(t.openNetwork(network), onTap: () => _open(o))
          else
            BigButton(t.yesLive, busy: _busy, onTap: () => _ask(o)),
          BigButton(t.remindIn30, kind: Kind.plain, busy: _busy, onTap: () => _later(post, o)),
          Wrap(
            alignment: WrapAlignment.center,
            spacing: 20,
            children: [
              if (text.isNotEmpty)
                TextAction(
                  t.copyAgain,
                  onTap: () async {
                    await _copy(post, o);
                    if (context.mounted) say(context, t.copied);
                  },
                ),
              if (Phone.knows(o.platform)) TextAction(t.yesLive, onTap: () => _ask(o)),
            ],
          ),
        ],
      ),
      children: [_Card(post, o, text, media), _steps(context, post, o, text, media)],
    );
  }

  Widget _steps(BuildContext context, Post post, Outlet o, String text, List<Media> media) {
    final t = context.t, network = networkName(o.platform), n = media.length;
    final videos = media.where((m) => m.isVideo).length;
    final music = o.platform == 'instagram' || o.platform == 'tiktok';
    return RowCard(inset: 0, [
      _Step(
        done: text.isNotEmpty,
        number: 1,
        title: text.isEmpty ? t.noTextToCopy : t.textCopied,
        sub: text.isEmpty ? '' : t.textCopiedSub,
      ),
      if (n > 0)
        _Step(
          done: _kept == _Kept.done,
          busy: _kept == _Kept.running || _kept == _Kept.nothing,
          number: 2,
          title: switch (_kept) {
            _Kept.done when videos == 0 => t.mediaSaved(n),
            _Kept.done when videos == n => t.videoSaved(n),
            _Kept.done => t.filesSaved('$n'),
            _Kept.failed => t.mediaNotSaved,
            _ => t.savingMedia(n),
          },
          sub: _kept == _Kept.failed ? t.mediaNotSavedSub(network) : t.mediaSavedSub,
          end: _kept == _Kept.failed
              ? SmallButton(_files.isEmpty ? t.tryAgain : t.shareIt, onTap: () => _share(post, o))
              : null,
        ),
      _Step(
        number: n > 0 ? 3 : 2,
        title: music ? t.finishMusic : t.finishTouch,
        sub: t.finishSub(network),
      ),
    ]);
  }
}

class _Card extends StatelessWidget {
  const _Card(this.post, this.outlet, this.text, this.media);

  final Post post;
  final Outlet outlet;
  final String text;
  final List<Media> media;

  @override
  Widget build(BuildContext context) {
    final c = context.c, at = outlet.ownTime ?? post.plannedAt, cover = media.firstOrNull;
    return PmCard(
      padding: const EdgeInsets.all(14),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 14,
        children: [
          if (cover != null) Cover(cover, size: 80, radius: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 6,
              children: [
                Row(
                  spacing: 8,
                  children: [
                    NetworkMark(outlet.platform),
                    if (at != null)
                      Expanded(
                        child: Text(
                          context.t.plannedAtTime(
                            at.sameDay(DateTime.now()) ? context.clock(at) : context.dayAndTime(at),
                          ),
                          style: Ty.subS.on(c.ink),
                        ),
                      ),
                  ],
                ),
                if (text.isNotEmpty)
                  Text(
                    text.replaceAll(RegExp(r'\s*\n\s*'), ' '),
                    maxLines: 3,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.body.on(c.ink2),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _Step extends StatelessWidget {
  const _Step({
    required this.number,
    required this.title,
    required this.sub,
    this.done = false,
    this.busy = false,
    this.end,
  });

  final int number;
  final String title, sub;
  final bool done, busy;
  final Widget? end;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return PmRow(
      title: title,
      sub: sub,
      end: end,
      lead: AnimatedContainer(
        duration: Motion.tab,
        width: 28,
        height: 28,
        alignment: Alignment.center,
        decoration: BoxDecoration(shape: BoxShape.circle, color: done ? c.okSoft : c.soft),
        child: busy
            ? SizedBox.square(
                dimension: 14,
                child: CircularProgressIndicator(strokeWidth: 2, color: c.brandText),
              )
            : done
            ? PmIcon('check', size: 15, color: c.ok)
            : Text('$number', style: Ty.capS.on(c.brandText)),
      ),
    );
  }
}

/// Closes with the link to the post, empty without one, and with null for "not yet".
class _LiveSheet extends StatefulWidget {
  const _LiveSheet(this.network);

  final String network;

  @override
  State<_LiveSheet> createState() => _LiveSheetState();
}

class _LiveSheetState extends State<_LiveSheet> {
  final _link = TextEditingController();
  bool _open = false;

  @override
  void dispose() {
    _link.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return Column(
      children: [
        const SizedBox(height: 8),
        Container(
          width: 58,
          height: 58,
          alignment: Alignment.center,
          decoration: BoxDecoration(color: c.okSoft, borderRadius: BorderRadius.circular(18)),
          child: PmIcon('circle-check', size: 28, color: c.ok),
        ),
        const SizedBox(height: 14),
        Semantics(
          header: true,
          child: Text(
            t.isItLive(widget.network),
            textAlign: TextAlign.center,
            style: Ty.title.on(c.ink),
          ),
        ),
        const SizedBox(height: 4),
        Text(t.isItLiveSub, textAlign: TextAlign.center, style: Ty.body.on(c.ink2)),
        const SizedBox(height: 6),
        if (_open)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Field(
              label: t.postLinkLabel,
              controller: _link,
              autofocus: true,
              keyboard: TextInputType.url,
            ),
          )
        else
          TextAction(t.addPostLink, onTap: () => setState(() => _open = true)),
        const SizedBox(height: 6),
        BigButton(t.yesLive, onTap: () => Navigator.of(context).pop(_address(_link.text))),
        const SizedBox(height: 8),
        BigButton(t.notYet, kind: Kind.plain, onTap: () => Navigator.of(context).pop()),
      ],
    );
  }

  static String _address(String typed) {
    final text = typed.trim();
    return text.isEmpty || text.startsWith(RegExp('https?://')) ? text : 'https://$text';
  }
}
