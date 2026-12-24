import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../core/offline.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/shell.dart';
import '../../ui/tab_header.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../compose/kept.dart';
import 'calendar.dart';
import 'post_card.dart';
import 'posts_data.dart';
import 'strips.dart';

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
    // The Now line walks on, and posts on their way are looked up until each channel is done.
    _minute = Timer.periodic(const Duration(seconds: 5), (tick) {
      if (!mounted || !TickerMode.valuesOf(context).enabled) return;
      final posts = ref.read(monthPostsProvider(_day.month1)).value ?? const [];
      final now = DateTime.now(), slow = tick.tick % 6 == 0;
      final due = posts.where((p) => p.state == PostState.planned && p.at!.isBefore(now));
      if (posts.any((p) => p.status == 'publishing') ||
          due.any((p) => p.goesOut && now.difference(p.at!).inMinutes < 5) ||
          slow && (due.isNotEmpty || posts.any((p) => p.state == PostState.sending))) {
        postsChanged(ref);
      }
      if (slow) setState(() {});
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
    final posts = ref.watch(monthPostsProvider(month)),
        slots = ref.watch(monthSlotsProvider(month)).value ?? const [];
    final failed = ref.watch(failedPostsProvider).value ?? const [];
    final all = posts.value, workspace = ref.watch(workspaceProvider).value;
    final plan = ref.watch(planProvider).value;
    final waiting = workspace == null || !workspace.approves
        ? 0
        : ref.watch(reviewsProvider(workspace.id)).value?.length ?? 0;
    final kept = ref.watch(keptHereProvider).where((k) => !k.isIdea).toList();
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
                  Reveal(
                    child: _month
                        ? null
                        : kept.isNotEmpty
                        ? KeptStrip(kept)
                        : ref.watch(offlineProvider)
                        ? const OfflineStrip()
                        : waiting > 0
                        ? ApprovalStrip(waiting)
                        : failed.isNotEmpty
                        ? null
                        : (plan?.pastDue ?? false) && plan!.canManage
                        ? const PaymentStrip()
                        : ref.watch(assistantHintProvider) &&
                              (all?.where((p) => p.state == PostState.live).length ?? 0) >= 3
                        ? const AssistantStrip()
                        : null,
                  ),
                  // A post that did not arrive shows beside whatever else waits.
                  Reveal(
                    child: _month || failed.isEmpty
                        ? null
                        : FailureStrip(
                            failed.first,
                            more: failed.length - 1,
                            onTap: () => _open(failed.first),
                          ),
                  ),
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
                    Turn(
                      page: _day.difference(DateTime(2020)).inDays * 2 + (_month ? 1 : 0),
                      child: DayTrail(
                        day: _day,
                        posts: all,
                        slots: slots,
                        plain: _month,
                        onOpen: _open,
                        onWrite: ref.watch(canWriteProvider) ? _write : null,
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
  const _Header({
    required this.day,
    required this.month,
    required this.summary,
    required this.onTitle,
  });

  final DateTime day;
  final bool month;
  final String? summary;
  final VoidCallback onTitle;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t;
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[];
    final only = ref.watch(channelFilterProvider);
    final chosen = channels.where((ch) => only.contains(ch.id)).toList();
    return TabHeader(
      title: month ? context.monthName(day) : context.weekday(day),
      onTitle: onTitle,
      under: Press(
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
      action: RoundButton(
        'bell',
        label: t.notifications,
        dot: (ref.watch(unreadProvider).value ?? 0) > 0,
        onTap: () => context.push('/notifications'),
      ),
    );
  }

  void _pick(BuildContext context, WidgetRef ref, List<Channel> channels) => showSheet<void>(
    context,
    (context) => Consumer(
      builder: (context, ref, _) {
        final only = ref.watch(channelFilterProvider),
            set = ref.read(channelFilterProvider.notifier).set;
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
                lead: Avatar(
                  url: ch.avatar,
                  name: ch.name,
                  platform: ch.platform,
                  size: 38,
                  ring: context.c.raised,
                ),
                end: Tick(only.contains(ch.id)),
                onTap: () =>
                    set(only.contains(ch.id) ? ({...only}..remove(ch.id)) : {...only, ch.id}),
              ),
            const SizedBox(height: 12),
            BigButton(context.t.done, onTap: () => Navigator.of(context).pop()),
          ],
        );
      },
    ),
  );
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
  final ValueChanged<DateTime?>? onWrite;

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now(), today = day.sameDay(now);
    final own = posts.where((p) => p.at!.sameDay(day)).toList();
    // Times close to each other, or to a post, are one choice for the eye.
    final free = <Slot>[];
    final write = onWrite;
    for (final s
        in write == null
            ? const <Slot>[]
            : slots.where((s) => s.at.sameDay(day) && s.at.isAfter(now))) {
      final near = [...free.map((f) => f.at), ...own.map((p) => p.at!)];
      if (near.every((at) => s.at.difference(at).inMinutes.abs() >= 60)) free.add(s);
      if (free.length == (own.isEmpty ? 3 : 2)) break;
    }
    if (own.isEmpty && !plain) {
      return _NothingYet(day: day, free: free, onWrite: onWrite);
    }

    // The node, the card, and where the node stands.
    final stops = <(DateTime, Widget, Widget, double?)>[
      for (final p in own)
        (p.at!, TrailNode(p.state), PostCard(p, flies: true, onTap: () => onOpen(p)), 16),
      for (final s in free)
        (s.at, const TrailNode(null), FreeSlot(s.at, onTap: () => write!(s.at)), null),
    ]..sort((a, b) => a.$1.compareTo(b.$1));
    if (plain) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          for (final (i, (_, _, card, _)) in stops.indexed) Rise(order: i, child: card),
          if (stops.isEmpty)
            Rise(child: Text(context.t.nothingThisDay, style: Ty.sub.on(context.c.ink3))),
        ],
      );
    }

    if (today) {
      final at = stops.indexWhere((s) => s.$1.isAfter(now));
      stops.insert(at < 0 ? stops.length : at, (
        now,
        const Bob(by: 2, child: PlaneDisc(size: 26)),
        _NowLine(now),
        null,
      ));
    }
    final after = day.plusDays(1), next = posts.where((p) => p.at!.sameDay(after)).toList();
    return _Drawn(
      path: (s) => Path()
        ..moveTo(13, 24)
        ..lineTo(13, s.height),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          for (final (i, (_, node, card, top)) in stops.indexed) _stop(i, node, card, top: top),
          if (next.isNotEmpty) ...[
            Rise(
              order: stops.length,
              child: Padding(
                padding: const EdgeInsetsDirectional.only(start: 40, top: 8),
                child: Text(context.fullDay(after), style: Ty.subS.on(context.c.ink2)),
              ),
            ),
            for (final (i, p) in next.indexed)
              _stop(
                stops.length + 1 + i,
                TrailNode(p.state),
                PostCard(p, flies: true, onTap: () => onOpen(p)),
                top: 16,
              ),
          ],
        ],
      ),
    );
  }

  static Widget _stop(int order, Widget node, Widget card, {double? top}) => Row(
    crossAxisAlignment: top == null ? CrossAxisAlignment.center : CrossAxisAlignment.start,
    spacing: 14,
    children: [
      Padding(
        padding: EdgeInsets.only(top: top ?? 0),
        child: Rise.pop(order: order, child: node),
      ),
      Expanded(
        child: Rise(order: order, child: card),
      ),
    ],
  );
}

/// The dashed trail behind its stops, drawn from the top when the day shows.
class _Drawn extends StatelessWidget {
  const _Drawn({required this.path, required this.child});

  final Path Function(Size size) path;
  final Widget child;

  @override
  Widget build(BuildContext context) => Once(
    duration: const Duration(milliseconds: 1000),
    curve: Curves.easeInOutCubic,
    builder: (context, t) => CustomPaint(
      painter: TrailPainter(path, color: context.c.trail, progress: t),
      child: child,
    ),
  );
}

class _NowLine extends StatelessWidget {
  const _NowLine(this.now);

  final DateTime now;

  @override
  Widget build(BuildContext context) => Row(
    spacing: 14,
    children: [
      Text(context.t.nowAt(context.clock(now)), style: Ty.capS.on(context.c.brandText)),
      Expanded(
        child: Once(
          after: const Duration(milliseconds: 200),
          builder: (context, t) => FractionallySizedBox(
            alignment: AlignmentDirectional.centerStart,
            widthFactor: t,
            child: Container(height: 1.5, color: context.c.brandText.withValues(alpha: .25)),
          ),
        ),
      ),
    ],
  );
}

/// A day without posts: the plane waits, and the free times are one tap away.
class _NothingYet extends StatelessWidget {
  const _NothingYet({required this.day, required this.free, required this.onWrite});

  final DateTime day;
  final List<Slot> free;
  final ValueChanged<DateTime?>? onWrite;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, write = onWrite;
    final past = write == null || day.isBefore(DateTime.now().day0);
    final body = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 10,
      children: [
        Center(
          child: Rise.pop(
            child: Bob(by: 4, child: PlaneDisc(size: past ? 72 : 96)),
          ),
        ),
        const SizedBox(height: 14),
        Rise(
          order: 2,
          child: Padding(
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
        ),
        const SizedBox(height: 10),
        for (final (i, s) in free.indexed)
          DayTrail._stop(
            4 + i * 2,
            const TrailNode(null),
            FreeSlot(s.at, onTap: () => write!(s.at)),
          ),
        if (!past && free.isEmpty)
          Padding(
            padding: const EdgeInsetsDirectional.only(start: 40),
            child: BigButton(t.writePost, onTap: () => write(null)),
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
    );
    return past
        ? body
        : _Drawn(
            path: (s) => Path()
              ..moveTo(s.width / 2 - 30, 74)
              ..cubicTo(s.width / 2 - 80, 116, 13, 84, 13, 168)
              ..lineTo(13, s.height),
            child: body,
          );
  }
}
