import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/shell.dart';
import '../../ui/tokens.dart';
import 'calendar.dart';
import 'post_card.dart';
import 'posts_data.dart';

/// The first page: the chosen day as a trail, with what went out, now, what comes and what is free.
class PostsPage extends ConsumerStatefulWidget {
  const PostsPage({super.key});

  @override
  ConsumerState<PostsPage> createState() => _PostsPageState();
}

class _PostsPageState extends ConsumerState<PostsPage> with WidgetsBindingObserver {
  DateTime _day = DateTime.now().day0;
  bool _month = false;
  Timer? _minute;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    // The Now line walks on; posts on their way are looked up more often.
    _minute = Timer.periodic(const Duration(seconds: 30), (_) {
      if (!mounted || !TickerMode.valuesOf(context).enabled) return;
      final posts = ref.read(monthPostsProvider(_day.month1)).value ?? const [];
      final now = DateTime.now();
      if (posts.any((p) => p.state == PostState.sending || (p.state == PostState.planned && p.at!.isBefore(now)))) {
        postsChanged(ref);
      }
      setState(() {});
    });
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      postsChanged(ref);
      ref.invalidate(unreadProvider);
    }
  }

  @override
  void dispose() {
    _minute?.cancel();
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  Future<void> _refresh() async {
    postsChanged(ref);
    ref
      ..invalidate(unreadProvider)
      ..invalidate(channelsProvider);
    await Future<void>.delayed(const Duration(milliseconds: 600));
  }

  void _open(Post post) => context.push('/post/${post.id}', extra: post);
  void _write(DateTime? at) => context.push('/compose', extra: at);

  @override
  Widget build(BuildContext context) {
    final month = _day.month1;
    final posts = ref.watch(monthPostsProvider(month)), slots = ref.watch(monthSlotsProvider(month)).value ?? const [];
    final failed = ref.watch(failedPostsProvider).value ?? const [];
    final all = posts.value;
    return SafeArea(
      bottom: false,
      child: Column(
        children: [
          _Header(
            day: _day,
            month: _month,
            summary: all == null ? null : _summary(context, all, slots),
            onTitle: () => setState(() => _month = !_month),
          ),
          Expanded(
            child: PullToRefresh(
              onRefresh: _refresh,
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(parent: BouncingScrollPhysics()),
                padding: EdgeInsets.fromLTRB(20, 8, 20, barSpace(context) + 16),
                children: [
                  CalendarBox(
                    day: _day,
                    month: _month,
                    posts: all ?? const [],
                    onDay: (day) => setState(() => _day = day),
                    onMonth: (open) => setState(() => _month = open),
                  ),
                  if (failed.isNotEmpty && !_month) FailureStrip(failed.first, more: failed.length - 1, onTap: () => _open(failed.first)),
                  const SizedBox(height: 16),
                  if (_month)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: Text(context.fullDay(_day), style: Ty.subS.on(context.c.ink2)),
                    ),
                  if (all == null)
                    posts.hasError
                        ? TroubleBox(posts.error!, onRetry: () => postsChanged(ref))
                        : const Skeleton([126, 126, 52])
                  else
                    AnimatedSwitcher(
                      duration: Motion.tab,
                      layoutBuilder: (now, before) => Stack(children: [...before, ?now]),
                      child: DayTrail(
                        key: ValueKey((_day, _month)),
                        day: _day,
                        posts: all,
                        slots: slots,
                        plain: _month,
                        onOpen: _open,
                        onWrite: _write,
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

  String _summary(BuildContext context, List<Post> all, List<Slot> slots) {
    final week = context.weekStart(DateTime.now()), next = week.plusDays(7);
    return [
      context.t.monthSummaryA(
        all.where((p) => p.at!.month == _day.month && p.at!.year == _day.year).length,
      ),
      context.t.monthSummaryB(
        slots.where((s) => !s.at.isBefore(week) && s.at.isBefore(next)).length,
      ),
    ].join(' · ');
  }
}

class _Header extends ConsumerWidget {
  const _Header({required this.day, required this.month, required this.summary, required this.onTitle});

  final DateTime day;
  final bool month;
  final String? summary;
  final VoidCallback onTitle;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t;
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[];
    final only = ref.watch(channelFilterProvider);
    final workspace = ref.watch(workspaceProvider).value;
    final chosen = channels.where((ch) => only.contains(ch.id)).toList();
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 6, 20, 6),
      child: Row(
        spacing: 16,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(
                  header: true,
                  child: Press(
                    onTap: onTitle,
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      child: Text(month ? context.monthName(day) : context.weekday(day), style: Ty.large.on(c.ink)),
                    ),
                  ),
                ),
                Press(
                  onTap: channels.length < 2 ? null : () => _pick(context, ref, channels),
                  child: Padding(
                    padding: const EdgeInsets.only(bottom: 8),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      spacing: 6,
                      children: [
                        Flexible(
                          child: Text(
                            [
                              if (!month) context.shortDate(day),
                              if (month && summary != null) summary!,
                              if (!month && channels.length > 1)
                                chosen.isEmpty
                                    ? t.allChannels
                                    : chosen.length == 1
                                    ? chosen.first.name
                                    : t.channelCount(chosen.length),
                            ].join('  ·  '),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: Ty.sub.on(chosen.isEmpty ? c.ink3 : c.brandText),
                          ),
                        ),
                        if (!month && channels.length > 1)
                          PmIcon('chevron-down', size: 14, color: chosen.isEmpty ? c.ink3 : c.brandText),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
          RoundButton(
            'bell',
            label: t.notifications,
            dot: (ref.watch(unreadProvider).value ?? 0) > 0,
            onTap: () => context.push('/notifications'),
          ),
          Press(
            label: t.account,
            onTap: () => context.push('/account'),
            child: Avatar(url: workspace?.avatar ?? '', name: workspace?.name ?? '', size: 44),
          ),
        ],
      ),
    );
  }

  void _pick(BuildContext context, WidgetRef ref, List<Channel> channels) => showSheet<void>(
    context,
    (context) => Consumer(
      builder: (context, ref, _) {
        final only = ref.watch(channelFilterProvider), set = ref.read(channelFilterProvider.notifier).set;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SheetTitle(context.t.showChannels),
            PmRow(
              title: context.t.allChannels,
              icon: 'calendar-days',
              end: Tick(only.isEmpty),
              onTap: () => set(const {}),
            ),
            for (final ch in channels)
              PmRow(
                title: ch.name,
                sub: networkName(ch.platform),
                lead: Avatar(url: ch.avatar, name: ch.name, platform: ch.platform, size: 38, ring: context.c.raised),
                end: Tick(only.contains(ch.id)),
                onTap: () => set(only.contains(ch.id) ? ({...only}..remove(ch.id)) : {...only, ch.id}),
              ),
            const SizedBox(height: 12),
            BigButton(context.t.done, onTap: () => Navigator.of(context).pop()),
          ],
        );
      },
    ),
  );
}

/// A post that did not arrive: opens from above so that it is not missed.
class FailureStrip extends StatelessWidget {
  const FailureStrip(this.post, {super.key, required this.more, required this.onTap});

  final Post post;
  final int more;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, outlet = post.outlets.where((o) => o.isFailed).firstOrNull;
    final network = networkName(outlet?.platform ?? '');
    return TweenAnimationBuilder(
      tween: Tween(begin: context.calm ? 1.0 : 0.0, end: 1.0),
      duration: const Duration(milliseconds: 400),
      curve: Motion.settle,
      builder: (_, v, child) => ClipRect(
        child: Align(alignment: Alignment.bottomCenter, heightFactor: v, child: child),
      ),
      child: Padding(
        padding: const EdgeInsets.only(top: 12),
        child: Press(
          onTap: onTap,
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
            decoration: BoxDecoration(color: c.badSoft, borderRadius: BorderRadius.circular(Radii.m)),
            child: Row(
              spacing: 10,
              children: [
                PmIcon('triangle-alert', size: 20, color: c.bad),
                Expanded(
                  child: Text(
                    more > 0
                        ? t.failedMany(more + 1)
                        : post.at == null
                        ? t.failedOn(network)
                        : t.failedOnDay(context.dayWord(post.at!), network),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.subM.on(c.bad),
                  ),
                ),
                Text(t.fix, style: Ty.subS.on(c.bad)),
                PmIcon('chevron-right', size: 16, color: c.bad, flip: true),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// The posts and free times of a day on the dashed trail, and what comes the day after.
class DayTrail extends StatelessWidget {
  const DayTrail({
    super.key,
    required this.day,
    required this.posts,
    required this.slots,
    required this.plain,
    required this.onOpen,
    required this.onWrite,
  });

  final DateTime day;
  final List<Post> posts;
  final List<Slot> slots;

  /// Under the month only the posts, without the trail.
  final bool plain;
  final ValueChanged<Post> onOpen;
  final ValueChanged<DateTime?> onWrite;

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now(), today = day.sameDay(now);
    final own = posts.where((p) => p.at!.sameDay(day)).toList();
    // Times close to each other, or to a post, are one choice for the eye.
    final free = <Slot>[];
    for (final s in slots.where((s) => s.at.sameDay(day) && s.at.isAfter(now))) {
      final near = [...free.map((f) => f.at), ...own.map((p) => p.at!)];
      if (near.every((at) => s.at.difference(at).inMinutes.abs() >= 60)) free.add(s);
      if (free.length == (own.isEmpty ? 3 : 2)) break;
    }
    if (own.isEmpty && !plain) {
      return _NothingYet(day: day, free: free, onWrite: onWrite);
    }

    Widget row(Widget node, Widget card, {double? top}) => plain ? card : _stop(node, card, top: top);
    final stops = <(DateTime, Widget)>[
      for (final p in own)
        (p.at!, row(TrailNode(p.state), PostCard(p, onTap: () => onOpen(p)), top: 16)),
      for (final s in free)
        (s.at, row(const TrailNode(null), FreeSlot(s.at, onTap: () => onWrite(s.at)))),
    ]..sort((a, b) => a.$1.compareTo(b.$1));
    if (plain) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          for (final (_, stop) in stops) stop,
          if (stops.isEmpty) Text(context.t.nothingThisDay, style: Ty.sub.on(context.c.ink3)),
        ],
      );
    }

    if (today) {
      final at = stops.indexWhere((s) => s.$1.isAfter(now));
      stops.insert(at < 0 ? stops.length : at, (now, _NowLine(now)));
    }
    final after = day.plusDays(1), next = posts.where((p) => p.at!.sameDay(after)).toList();
    return CustomPaint(
      painter: TrailPainter(
        (s) => Path()
          ..moveTo(13, 24)
          ..lineTo(13, s.height),
        color: context.c.trail,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          for (final (_, stop) in stops) stop,
          if (next.isNotEmpty) ...[
            Padding(
              padding: const EdgeInsetsDirectional.only(start: 40, top: 8),
              child: Text(context.fullDay(after), style: Ty.subS.on(context.c.ink2)),
            ),
            for (final p in next) _stop(TrailNode(p.state), PostCard(p, onTap: () => onOpen(p)), top: 16),
          ],
        ],
      ),
    );
  }

  static Widget _stop(Widget node, Widget card, {double? top}) => Row(
    crossAxisAlignment: top == null ? CrossAxisAlignment.center : CrossAxisAlignment.start,
    spacing: 14,
    children: [
      Padding(padding: EdgeInsets.only(top: top ?? 0), child: node),
      Expanded(child: card),
    ],
  );
}

class _NowLine extends StatelessWidget {
  const _NowLine(this.now);

  final DateTime now;

  @override
  Widget build(BuildContext context) => Row(
    spacing: 14,
    children: [
      const PlaneDisc(size: 26),
      Text(context.t.nowAt(context.clock(now)), style: Ty.capS.on(context.c.brandText)),
      Expanded(
        child: Container(height: 1.5, color: context.c.brandText.withValues(alpha: .25)),
      ),
    ],
  );
}

/// A day without posts: the plane waits, and the free times are one tap away.
class _NothingYet extends StatelessWidget {
  const _NothingYet({required this.day, required this.free, required this.onWrite});

  final DateTime day;
  final List<Slot> free;
  final ValueChanged<DateTime?> onWrite;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, past = day.isBefore(DateTime.now().day0);
    return CustomPaint(
      painter: past
          ? null
          : TrailPainter(
              (s) => Path()
                ..moveTo(s.width / 2 - 30, 74)
                ..cubicTo(s.width / 2 - 80, 116, 13, 84, 13, 168)
                ..lineTo(13, s.height),
              color: c.trail,
            ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          Center(child: PlaneDisc(size: past ? 72 : 96)),
          const SizedBox(height: 14),
          Padding(
            padding: EdgeInsetsDirectional.only(start: past ? 0 : 40),
            child: Column(
              crossAxisAlignment: past ? CrossAxisAlignment.center : CrossAxisAlignment.start,
              spacing: 6,
              children: [
                Text(past ? t.nothingThisDay : t.nothingPlanned, style: Ty.title.on(c.ink)),
                if (!past)
                  Text(
                    free.isEmpty ? t.nothingPlannedText : t.freeTimesText(free.length),
                    style: Ty.body.on(c.ink2),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 10),
          for (final s in free)
            DayTrail._stop(const TrailNode(null), FreeSlot(s.at, onTap: () => onWrite(s.at))),
          if (!past && free.isEmpty)
            Padding(
              padding: const EdgeInsetsDirectional.only(start: 40),
              child: BigButton(t.writePost, onTap: () => onWrite(null)),
            ),
          if (free.isNotEmpty)
            Padding(
              padding: const EdgeInsetsDirectional.only(start: 40, top: 8),
              child: Row(
                spacing: 8,
                children: [
                  PmIcon('clock', size: 16, color: c.ink3),
                  Expanded(child: Text(t.fromPostingTimes, style: Ty.sub.on(c.ink3))),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
