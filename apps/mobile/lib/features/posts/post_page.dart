import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';
import 'package:share_plus/share_plus.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../compose/time_sheet.dart';
import '../plans/buy.dart';
import 'post_card.dart';
import 'post_numbers.dart';
import 'posts_data.dart';

final postProvider = FutureProvider.autoDispose.family<Post, String>(
  (ref, id) async => Post.of(await ref.watch(apiProvider).get('/publications/$id')),
);

/// One post: planned, on its way, live, or not arrived.
class PostPage extends ConsumerStatefulWidget {
  const PostPage(this.id, {super.key, this.known});

  final String id;
  final Post? known;

  @override
  ConsumerState<PostPage> createState() => _PostPageState();
}

class _PostPageState extends ConsumerState<PostPage> {
  Timer? _poll;
  bool _busy = false, _wasSending = false;

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  void _watch(Post post) {
    final sending = post.state == PostState.sending;
    if (sending && _poll == null) {
      // A channel that is tried again takes minutes.
      _poll = Timer.periodic(
        Duration(seconds: post.status == 'publishing' ? 3 : 15),
        (_) => ref.invalidate(postProvider(widget.id)),
      );
    } else if (!sending && _poll != null) {
      _poll!.cancel();
      _poll = null;
    }
    if (_wasSending && !sending) {
      post.state == PostState.live ? HapticFeedback.heavyImpact() : HapticFeedback.vibrate();
      WidgetsBinding.instance.addPostFrameCallback((_) => postsChanged(ref));
    }
    _wasSending = sending;
  }

  /// A published post also asks its networks for newer numbers.
  Future<void> _refresh(Post post) async {
    if (post.outlets.any((o) => o.isLive && !o.byPerson) && ref.read(canWriteProvider)) {
      try {
        await ref.read(apiProvider).post('/analytics/refresh', {
          'workspace_id': (await ref.read(workspaceProvider.future)).id,
          'publication_id': post.id,
        });
      } on ApiError {
        // The numbers we have stay.
      }
    }
    if (!mounted) return;
    ref.invalidate(postNumbersProvider(post.id));
    ref.invalidate(postProvider(widget.id));
    await ref.read(postProvider(widget.id).future);
  }

  Future<bool> _do(Future<void> Function(Api api) action) async {
    if (_busy) return false;
    setState(() => _busy = true);
    try {
      await withPlan(context, ref, () => action(ref.read(apiProvider)));
      return true;
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
      return false;
    } finally {
      if (mounted) {
        ref.invalidate(postProvider(widget.id));
        postsChanged(ref);
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _move(Post post) async {
    final choice = await pickTime(
      context,
      at: post.plannedAt,
      channelIds: [for (final o in post.outlets) o.channelId],
      moving: true,
    );
    if (choice == null || !mounted) return;
    if (choice.at == null) return _now(post, sure: true);
    final done = await _do(
      (api) => api.put('/publications/${post.id}', {
        'expected_revision': post.revision,
        'scheduled_at': choice.at!.iso,
      }),
    );
    if (done && mounted) say(context, context.t.movedTo(context.dayAndTime(choice.at!)));
  }

  Future<void> _now(Post post, {bool sure = false}) async {
    final t = context.t;
    if (!sure &&
        !await confirm(
          context,
          title: t.postNowTitle,
          text: t.postNowText(post.outlets.length),
          yes: t.postNow,
          danger: false,
        )) {
      return;
    }
    await _do(
      (api) =>
          api.post('/publications/${post.id}/publish-now', {'expected_revision': post.revision}),
    );
  }

  Future<void> _delete(Post post) async {
    final t = context.t;
    if (!await confirm(context, title: t.deletePostTitle, text: t.deletePostText, yes: t.delete)) {
      return;
    }
    final done = await _do(
      (api) => api.delete('/publications/${post.id}', {
        'confirm': true,
        'expected_revision': post.revision,
      }),
    );
    if (done && mounted) context.pop();
  }

  void _edit(Post post) => context.push('/compose/${post.id}').then((_) {
    if (mounted) ref.invalidate(postProvider(widget.id));
  });

  void _turn(Post post, Outlet o) =>
      context.push('/ready/${post.id}?channel=${o.channelId}').then((_) {
        if (mounted) ref.invalidate(postProvider(widget.id));
      });

  void _again(Post post) => context.push('/compose', extra: post);

  void _more(Post post) => showSheet<void>(context, (sheet) {
    final t = context.t, planned = post.state == PostState.planned;
    void run(VoidCallback action) {
      Navigator.of(sheet).pop();
      action();
    }

    return Column(
      children: [
        if (planned)
          PmRow(
            icon: 'undo-2',
            title: t.backToDraft,
            sub: t.backToDraftText,
            chevron: false,
            onTap: () => run(
              () => _do(
                (api) => api.post('/publications/${post.id}/cancel', {
                  'expected_revision': post.revision,
                }),
              ),
            ),
          ),
        PmRow(
          icon: 'repeat-2',
          title: t.useAgain,
          sub: t.useAgainText,
          chevron: false,
          onTap: () => run(() => _again(post)),
        ),
        PmRow(
          icon: 'trash-2',
          iconColor: context.c.bad,
          iconGround: context.c.badSoft,
          title: t.deletePost,
          titleColor: context.c.bad,
          chevron: false,
          onTap: () => run(() => _delete(post)),
        ),
      ],
    );
  });

  @override
  Widget build(BuildContext context) {
    final answer = ref.watch(postProvider(widget.id)), post = answer.value ?? widget.known;
    if (post == null) {
      return PmPage(
        bar: const NavBar(),
        children: [
          answer.hasError
              ? TroubleBox(answer.error!, onRetry: () => ref.invalidate(postProvider(widget.id)))
              : const Skeleton([290, 60, 190]),
        ],
      );
    }
    _watch(post);
    final t = context.t, writes = ref.watch(canWriteProvider);
    return PmPage(
      show: post.state,
      bar: NavBar(
        end: post.state == PostState.sending || !writes
            ? null
            : RoundButton('ellipsis', label: t.more, onTap: () => _more(post)),
      ),
      onRefresh: () => _refresh(post),
      foot: !writes
          ? null
          : switch (post.state) {
              // Nothing is left for PostMovo to send.
              PostState.planned
                  when post.due != null && post.outlets.every((o) => o.byPerson || o.isLive) =>
                BigButton(t.getReady, onTap: () => _turn(post, post.due!)),
              PostState.planned => Row(
                spacing: 10,
                children: [
                  Expanded(
                    // "Post now" would only bring the reminder forward.
                    child:
                        post.outlets.every((o) => o.byPerson || o.isLive) && post.turns.isNotEmpty
                        ? BigButton(
                            t.getReady,
                            kind: Kind.soft,
                            onTap: () => _turn(post, post.turns.first),
                          )
                        : BigButton(
                            t.postNow,
                            kind: Kind.soft,
                            busy: _busy,
                            onTap: () => _now(post),
                          ),
                  ),
                  Expanded(child: BigButton(t.edit, onTap: () => _edit(post))),
                ],
              ),
              PostState.draft => BigButton(t.goOnWriting, onTap: () => _edit(post)),
              _ => null,
            },
      children: switch (post.state) {
        PostState.sending => _sending(post),
        PostState.live => _live(post),
        PostState.failed || PostState.partly => _failed(post),
        _ => _planned(post),
      },
    );
  }

  List<Widget> _planned(Post post) {
    final c = context.c, t = context.t, at = post.plannedAt;
    final channels = {
      for (final ch in ref.watch(channelsProvider).value ?? const <Channel>[]) ch.id: ch,
    };
    return [
      if (post.cover != null) _Hero(post),
      Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(at == null ? t.stateDraft : context.dayAndTime(at), style: Ty.title.on(c.ink)),
                Text(
                  at == null ? t.noTimeYet : stateWords(context, post).$1,
                  style: Ty.sub.on(c.ink3),
                ),
              ],
            ),
          ),
          if (post.state == PostState.planned && ref.watch(canWriteProvider))
            SmallButton(t.change, onTap: () => _move(post)),
        ],
      ),
      if (post.text.isNotEmpty) SelectableText(post.text, style: Ty.body.on(c.ink)),
      if (post.outlets.isNotEmpty)
        RowCard(inset: 55, [
          for (final o in post.outlets)
            () {
              final out = !o.isLive && !o.byPerson && (channels[o.channelId]?.signedOut ?? false);
              return PmRow(
                lead: Avatar(url: o.avatar, name: o.name, platform: o.platform),
                title: o.name,
                sub: out ? t.signedOutBy(networkName(o.platform)) : networkName(o.platform),
                subColor: out ? c.bad : null,
                end: o.isLive
                    ? _Mark('check', t.stateLive, c.ok)
                    : o.waitsForPerson
                    ? (o == post.due
                          ? SmallButton(t.getReady, kind: Kind.primary, onTap: () => _turn(post, o))
                          : _Mark('bell', t.youPostIt, c.brandText))
                    : out
                    ? SmallButton(
                        t.signIn,
                        kind: Kind.primary,
                        onTap: () => context.push('/channels/${o.channelId}/sign-in'),
                      )
                    : _Mark('check', post.state == PostState.planned ? t.ready : t.chosen, c.ok),
              );
            }(),
        ]),
    ];
  }

  List<Widget> _sending(Post post) {
    final c = context.c, t = context.t;
    return [
      _Going(post),
      Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(post.triesAgain ? t.tryingAgain : t.goingOut, style: Ty.title.on(c.ink)),
          Text(post.triesAgain ? t.tryingAgainText : t.goingOutText, style: Ty.sub.on(c.ink3)),
        ],
      ),
      RowCard(inset: 55, [
        for (final o in post.outlets)
          PmRow(
            lead: Avatar(url: o.avatar, name: o.name, platform: o.platform),
            title: o.name,
            sub: switch (o.status) {
              'failed' when o.triesAgain => o.error ?? t.tryingAgain,
              'published' => t.liveSince(context.clock(o.at ?? DateTime.now())),
              'failed' => o.error ?? t.stateFailed,
              'publishing' => t.sendingNow,
              _ => t.isNext,
            },
            subColor: o.isFailed ? c.bad : null,
            end: Swap(
              from: .5,
              child: KeyedSubtree(
                key: ValueKey(o.status),
                child: switch (o.status) {
                  'failed' when o.triesAgain => PmIcon('refresh-cw', size: 20, color: c.brandText),
                  'published' => _Mark('check', t.stateLive, c.ok),
                  'failed' => PmIcon('triangle-alert', size: 20, color: c.bad),
                  'publishing' => SizedBox.square(
                    dimension: 20,
                    child: CircularProgressIndicator(strokeWidth: 2.5, color: c.brandText),
                  ),
                  _ => PmIcon('clock', size: 20, color: c.ink3),
                },
              ),
            ),
          ),
      ]),
    ];
  }

  List<Widget> _failed(Post post) {
    final c = context.c, t = context.t;
    final bad = post.outlets.where((o) => o.isFailed).toList(),
        waiting = post.outlets.where((o) => o.triesAgain).toList(),
        good = post.outlets.where((o) => o.isLive).toList();
    final partly = post.state == PostState.partly;
    return [
      Row(
        spacing: 14,
        children: [
          if (post.cover != null)
            CoverFlight(post.id, child: Cover(post.cover!, size: 88, radius: 20)),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 5,
              children: [
                Pill(
                  partly ? t.partlyLive : t.stateFailed,
                  icon: 'triangle-alert',
                  color: partly ? c.warn : c.bad,
                  ground: partly ? c.warnSoft : c.badSoft,
                ),
                Text(
                  partly ? t.someDidNotGo(bad.length, post.outlets.length) : t.didNotGo,
                  style: Ty.title.on(c.ink),
                ),
                if (post.at != null) Text(context.dayAndTime(post.at!), style: Ty.sub.on(c.ink3)),
              ],
            ),
          ),
        ],
      ),
      for (final o in bad) _failure(post, o, only: bad.length == 1),
      if (bad.length > 1 && ref.watch(canWriteProvider)) Center(child: _skip(post, t.skipFailed)),
      if (waiting.isNotEmpty)
        RowCard(inset: 55, [
          for (final o in waiting)
            PmRow(
              lead: Avatar(url: o.avatar, name: o.name, platform: o.platform),
              title: o.name,
              sub: networkName(o.platform),
              end: _Mark('refresh-cw', t.tryingAgain, c.brandText),
            ),
        ]),
      if (good.isNotEmpty) _liveCard(good, null),
      if (post.text.isNotEmpty) ...[
        Text(t.whatWeSent, style: Ty.subS.on(c.ink2)),
        PmCard(child: SelectableText(post.text, style: Ty.sub.on(c.ink2))),
      ],
    ];
  }

  /// The server puts the whole failure aside, so with several failed channels there is one key.
  Widget _skip(Post post, String label) => SmallButton(
    label,
    kind: Kind.plain,
    onTap: _busy
        ? null
        : () async {
            final done = await _do((api) => api.post('/publications/${post.id}/failure-dismissal'));
            if (done && mounted) context.pop();
          },
  );

  Widget _failure(Post post, Outlet o, {required bool only}) {
    final c = context.c, t = context.t, network = networkName(o.platform);
    final channel = (ref.watch(channelsProvider).value ?? const <Channel>[])
        .where((ch) => ch.id == o.channelId)
        .firstOrNull;
    final signIn =
        (channel?.signedOut ?? false) ||
        o.errorAction == 'reconnect' ||
        o.errorKind == 'auth' ||
        o.errorKind == 'reconnect';
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(Radii.l),
        border: Border.all(color: c.bad, width: 1.5),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 12,
        children: [
          Row(
            spacing: 12,
            children: [
              Avatar(url: o.avatar, name: o.name, platform: o.platform),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(network, style: Ty.bodyS.on(c.ink)),
                    Text(t.notPosted, style: Ty.sub.on(c.bad)),
                  ],
                ),
              ),
            ],
          ),
          Text(o.error ?? t.noReason(network), style: Ty.body.on(c.ink)),
          if (ref.watch(canWriteProvider))
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                if (signIn)
                  SmallButton(
                    t.signIn,
                    kind: Kind.primary,
                    onTap: () => context.push('/channels/${o.channelId}/sign-in'),
                  )
                else if (o.errorAction == 'retry')
                  SmallButton(
                    t.tryAgain,
                    kind: Kind.primary,
                    onTap: _busy
                        ? null
                        : () => _do(
                            (api) => api.post(
                              '/publications/${post.id}/renditions/${o.channelId}/retry',
                            ),
                          ),
                  )
                else
                  SmallButton(t.changeAndSend, kind: Kind.primary, onTap: () => _again(post)),
                if (only) _skip(post, t.skipNetwork(network)),
              ],
            ),
        ],
      ),
    );
  }

  Widget _liveCard(List<Outlet> outlets, PostNumbers? numbers) => RowCard(inset: 55, [
    for (final o in outlets)
      PmRow(
        lead: Avatar(url: o.avatar, name: o.name, platform: o.platform),
        title: o.name,
        sub: _why(o, numbers) ?? networkName(o.platform),
        maxSub: 3,
        end: _Mark('check', context.t.stateLive, context.c.ok),
        onTap: _signsIn(o, numbers)
            ? () => context.push('/channels/${o.channelId}/sign-in')
            : o.link == null
            ? null
            : () => _openLink(o.link!),
      ),
  ]);

  bool _signsIn(Outlet o, PostNumbers? numbers) =>
      !o.byPerson &&
      numbers?.byOutlet[o.id]?.missing == Missing.signIn &&
      ref.watch(canWriteProvider);

  /// Why a channel shows no numbers. Null when it has some, or is only waiting for the first.
  String? _why(Outlet o, PostNumbers? numbers) {
    if (numbers == null) return null;
    final t = context.t, network = networkName(o.platform);
    if (o.byPerson) return t.numbersByYou;
    return switch (numbers.byOutlet[o.id]?.missing) {
      Missing.quiet => t.numbersNone,
      Missing.later => t.numbersRetry,
      Missing.notPublic => t.numbersNotPublic(network),
      Missing.signIn => t.numbersSignIn(o.name),
      Missing.never => t.numbersNever(network),
      Missing.gone => t.notThereAnyMore(network),
      Missing.first || null => null,
    };
  }

  void _openLink(String link) => launchUrl(Uri.parse(link), mode: LaunchMode.externalApplication);

  List<Widget> _live(Post post) {
    final c = context.c, t = context.t, numbers = ref.watch(postNumbersProvider(post.id)).value;
    final totals = numbers?.totals ?? const <String, int>{};
    final shown = [
      for (final (key, name) in [
        ('seen', numbers?.byImpressions ?? false ? t.impressions : t.views),
        ('likes', t.likes),
        ('comments', t.comments),
        ('shares', t.shares),
        ('saves', t.saves),
      ])
        if (totals[key] case final int value) (name, value),
    ].take(3).toList();
    final bySeen = totals.containsKey('seen');
    int? part(Outlet o) {
      final own = numbers?.byOutlet[o.id];
      return own?.missing != null ? null : (bySeen ? own?.seen : own?.figures['likes']);
    }

    final most = post.outlets.map((o) => part(o) ?? 0).fold(0, (a, b) => a > b ? a : b);
    final waits = post.outlets.any(
      (o) =>
          !o.byPerson &&
          (numbers?.byOutlet[o.id]?.missing ?? Missing.first) == Missing.first &&
          numbers?.byOutlet[o.id]?.at == null,
    );
    final count = NumberFormat.decimalPattern(Localizations.localeOf(context).toString());
    final links = post.outlets.where((o) => o.link != null).toList();
    return [
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 14,
        children: [
          if (post.cover != null)
            CoverFlight(post.id, child: Cover(post.cover!, size: 100, radius: 20)),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 6,
              children: [
                Pill(t.stateLive, icon: 'check', color: c.ok, ground: c.okSoft),
                Text(
                  post.text,
                  maxLines: 4,
                  overflow: TextOverflow.ellipsis,
                  style: Ty.body.on(c.ink),
                ),
                if (post.at != null) Text(context.dayAndTime(post.at!), style: Ty.sub.on(c.ink3)),
              ],
            ),
          ),
        ],
      ),
      if (shown.isNotEmpty)
        PmCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 12,
            children: [
              Row(
                spacing: 14,
                children: [
                  for (final (name, value) in shown)
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          FittedBox(
                            fit: BoxFit.scaleDown,
                            child: CountUp(
                              value.toDouble(),
                              builder: (_, now) =>
                                  Text(count.format(now.round()), style: Ty.numS.on(c.ink)),
                            ),
                          ),
                          Text(name, style: Ty.sub.on(c.ink3)),
                        ],
                      ),
                    ),
                ],
              ),
              if (post.outlets.length > 1) ...[
                Divider(height: 1, color: c.line),
                Text(
                  !bySeen
                      ? t.likesByChannel
                      : numbers!.byImpressions
                      ? t.impressionsByChannel
                      : t.viewsByChannel,
                  style: Ty.subS.on(c.ink2),
                ),
                for (final o in post.outlets)
                  if (part(o) case final int value)
                    Row(
                      spacing: 10,
                      children: [
                        NetworkMark(o.platform, size: 24),
                        Expanded(child: _Bar(most == 0 ? 0 : value / most)),
                        SizedBox(
                          width: 52,
                          child: Text(
                            count.format(value),
                            textAlign: TextAlign.end,
                            style: Ty.subS.on(c.ink),
                          ),
                        ),
                      ],
                    )
                  else
                    Row(
                      spacing: 10,
                      children: [
                        NetworkMark(o.platform, size: 24),
                        Expanded(
                          child: Text(_why(o, numbers) ?? t.numbersNone, style: Ty.sub.on(c.ink3)),
                        ),
                      ],
                    ),
              ],
            ],
          ),
        )
      else
        _liveCard(post.outlets, numbers),
      RowCard([
        if ((numbers?.comments ?? 0) > 0)
          PmRow(
            icon: 'message-circle',
            title: t.commentCount(numbers!.comments),
            sub: numbers.unanswered == 0 ? null : t.waitingForAnswer(numbers.unanswered),
            onTap: () => context.go('/community'),
          ),
        if (shown.isNotEmpty)
          for (final o in links)
            PmRow(
              icon: 'arrow-up-right',
              title: t.openOn(networkName(o.platform)),
              onTap: () => _openLink(o.link!),
            ),
        if (ref.watch(canWriteProvider))
          PmRow(
            icon: 'repeat-2',
            title: t.useAgain,
            sub: t.useAgainText,
            onTap: () => _again(post),
          ),
        if (links.isNotEmpty)
          PmRow(
            icon: 'share',
            title: t.shareLink,
            onTap: () => SharePlus.instance.share(ShareParams(uri: Uri.parse(links.first.link!))),
          ),
      ]),
      if (numbers?.at != null || waits)
        Center(
          child: Text(
            numbers?.at == null ? t.numbersLater : t.numbersFrom(context.fromNow(numbers!.at!)),
            textAlign: TextAlign.center,
            style: Ty.cap.on(c.ink3),
          ),
        ),
    ];
  }
}

class _Mark extends StatelessWidget {
  const _Mark(this.icon, this.word, this.color);

  final String icon, word;
  final Color color;

  @override
  Widget build(BuildContext context) => Row(
    mainAxisSize: MainAxisSize.min,
    spacing: 5,
    children: [
      PmIcon(icon, size: 16, color: color),
      Text(word, style: Ty.subM.on(color)),
    ],
  );
}

class _Bar extends StatelessWidget {
  const _Bar(this.part);

  final double part;

  @override
  Widget build(BuildContext context) => Container(
    height: 10,
    alignment: AlignmentDirectional.centerStart,
    decoration: BoxDecoration(color: context.c.fill, borderRadius: BorderRadius.circular(5)),
    child: TweenAnimationBuilder(
      tween: Tween(begin: context.calm ? part : 0.0, end: part),
      duration: const Duration(milliseconds: 700),
      curve: Motion.settle,
      builder: (context, v, _) => FractionallySizedBox(
        widthFactor: v.clamp(.02, 1),
        child: Container(
          decoration: BoxDecoration(color: context.c.brand, borderRadius: BorderRadius.circular(5)),
        ),
      ),
    ),
  );
}

/// The pictures of a post at the top of its page; several can be swiped.
class _Hero extends StatefulWidget {
  const _Hero(this.post);

  final Post post;

  @override
  State<_Hero> createState() => _HeroState();
}

class _HeroState extends State<_Hero> {
  int _at = 0;

  @override
  Widget build(BuildContext context) {
    final media = widget.post.media.isEmpty ? [widget.post.cover!] : widget.post.media;
    final video = media.first.isVideo;
    return SizedBox(
      height: 290,
      child: Stack(
        children: [
          ClipRRect(
            borderRadius: BorderRadius.circular(28),
            child: PageView(
              onPageChanged: (i) => setState(() => _at = i),
              children: [
                for (final (i, m) in media.indexed)
                  Stack(
                    fit: StackFit.expand,
                    children: [
                      if (i == 0)
                        CoverFlight(widget.post.id, child: Picture(m.thumb, radius: 28))
                      else
                        Picture(m.thumb),
                      if (m.isVideo)
                        Center(
                          child: Container(
                            width: 60,
                            height: 60,
                            alignment: Alignment.center,
                            decoration: const BoxDecoration(
                              shape: BoxShape.circle,
                              color: Color(0x8C120A26),
                            ),
                            child: const PmIcon('play', size: 26, color: Color(0xFFFFFFFF)),
                          ),
                        ),
                    ],
                  ),
              ],
            ),
          ),
          PositionedDirectional(
            start: 14,
            bottom: 14,
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 11, vertical: 6),
              decoration: BoxDecoration(
                color: const Color(0x99120A26),
                borderRadius: BorderRadius.circular(14),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                spacing: 6,
                children: [
                  PmIcon(video ? 'play' : 'image', size: 14, color: const Color(0xFFFFFFFF)),
                  Text(
                    key: ValueKey(_at),
                    media.length > 1
                        ? '${_at + 1} / ${media.length}'
                        : (video ? context.t.oneVideo : context.t.onePhoto),
                    style: Ty.capS.on(const Color(0xFFFFFFFF)),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// The plane on its way, from the picture to the right edge, over and over.
class _Going extends StatefulWidget {
  const _Going(this.post);

  final Post post;

  @override
  State<_Going> createState() => _GoingState();
}

class _GoingState extends State<_Going> {
  int _round = 0;
  Timer? _again;

  @override
  void dispose() {
    _again?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Container(
    height: 220,
    clipBehavior: Clip.antiAlias,
    decoration: BoxDecoration(gradient: Palette.sky, borderRadius: BorderRadius.circular(28)),
    child: Stack(
      children: [
        Positioned.fill(
          child: Flight(
            key: ValueKey(_round),
            plane: 64,
            width: 3,
            dash: 7,
            gap: 10,
            duration: const Duration(milliseconds: 1900),
            path: (s) => Path()
              ..moveTo(54, 160)
              ..cubicTo(s.width * .3, 62, s.width * .5, 62, s.width * .62, 104)
              ..cubicTo(s.width * .7, 128, s.width * .78, 112, s.width * .86, 96),
            onDone: () => _again = Timer(const Duration(milliseconds: 900), () {
              if (mounted && !context.calm) setState(() => _round++);
            }),
          ),
        ),
        if (widget.post.cover != null)
          Positioned(left: 22, bottom: 22, child: Cover(widget.post.cover!, size: 76, radius: 18)),
      ],
    ),
  );
}
