import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../../ui/wheel.dart';
import '../plans/buy.dart';
import '../posts/posts_data.dart';
import 'account_data.dart';
import 'account_page.dart';

/// The times of each day of the week, 0 is Sunday.
typedef Week = Map<int, Set<int>>;

/// Days that share the same times stand on one card.
List<(List<int>, List<int>)> groupDays(Week week, int firstDay) {
  final cards = <String, (List<int>, List<int>)>{};
  for (var i = 0; i < 7; i++) {
    final day = (firstDay + i) % 7, times = (week[day] ?? const <int>{}).toList()..sort();
    if (times.isNotEmpty) (cards[times.join(',')] ??= ([], times)).$1.add(day);
  }
  return cards.values.toList();
}

final _zoneProvider = FutureProvider.family<String, String>((ref, channelId) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/posting-schedules/channel-settings', {
    'workspace_id': workspace.id,
    'social_account_id': channelId,
  });
  return (answer['effective_timezone'] as String? ?? '').replaceAll('_', ' ');
});

class TimesPage extends ConsumerStatefulWidget {
  const TimesPage({super.key, this.channelId});

  final String? channelId;

  @override
  ConsumerState<TimesPage> createState() => _TimesPageState();
}

class _TimesPageState extends ConsumerState<TimesPage> {
  late String? _id = widget.channelId;

  @override
  Widget build(BuildContext context) {
    final t = context.t,
        state = ref.watch(channelsProvider),
        channels = state.value ?? const <Channel>[];
    final channel =
        channelOf(channels, _id ?? '') ??
        // A channel the plan locks has times too, but nothing goes out at them.
        channels
            .where((ch) => !(ref.watch(planProvider).value?.locked.contains(ch.id) ?? false))
            .firstOrNull ??
        channels.firstOrNull;
    return PmPage(
      bar: NavBar(title: t.postingTimes),
      gap: 14,
      children: [
        if (channels.length > 1)
          SizedBox(
            height: 44,
            child: ListView.separated(
              scrollDirection: Axis.horizontal,
              clipBehavior: Clip.none,
              itemCount: channels.length,
              separatorBuilder: (_, _) => const SizedBox(width: 8),
              itemBuilder: (_, i) {
                final ch = channels[i],
                    twins = channels.where((o) => o.platform == ch.platform).length > 1;
                return Center(
                  child: PmChip(
                    twins ? ch.name : networkName(ch.platform),
                    mark: ch.platform,
                    on: ch.id == channel!.id,
                    iconOnly: ch.id != channel.id && !twins,
                    onTap: () => setState(() => _id = ch.id),
                  ),
                );
              },
            ),
          ),
        if (channel == null)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(channelsProvider))
              : const Skeleton([200, 80])
        else
          _Times(channel, key: ValueKey(channel.id)),
      ],
    );
  }
}

class _Times extends ConsumerStatefulWidget {
  const _Times(this.channel, {super.key});

  final Channel channel;

  @override
  ConsumerState<_Times> createState() => _TimesState();
}

class _TimesState extends ConsumerState<_Times> {
  /// What the person sees while the server is being told.
  Week? _wish;
  Future<void> _line = Future.value();
  bool _switching = false;

  String get _id => widget.channel.id;

  static Week _week(List<PostingTime> times) {
    final week = <int, Set<int>>{};
    for (final at in times) {
      (week[at.day] ??= {}).add(at.minutes);
    }
    return week;
  }

  void _change(void Function(Week week) edit) {
    HapticFeedback.selectionClick();
    final now = _wish ?? _week(ref.read(postingTimesProvider(_id)).value ?? const []);
    final next = {
      for (final e in now.entries) e.key: {...e.value},
    };
    edit(next);
    setState(() => _wish = next);
    _line = _line.then((_) => _send(next));
  }

  Future<void> _send(Week next) async {
    if (!mounted || next != _wish) return;
    final api = ref.read(apiProvider);
    try {
      final workspace = await ref.read(workspaceProvider.future);
      final there = await ref.read(postingTimesProvider(_id).future), known = _week(there);
      final gone = [
        for (final at in there)
          if (!(next[at.day]?.contains(at.minutes) ?? false)) at.id,
      ];
      for (var i = 0; i < gone.length; i += 7) {
        await api.post('/posting-schedules/batch-delete', {
          'workspace_id': workspace.id,
          'ids': gone.sublist(i, (i + 7).clamp(0, gone.length)),
        });
      }
      for (final MapEntry(key: day, value: times) in next.entries) {
        for (final at in times.difference(known[day] ?? const {})) {
          final hour = at ~/ 60, minute = at % 60;
          await api.post('/posting-schedules', {
            'workspace_id': workspace.id,
            'social_account_id': _id,
            'day_of_week': day,
            'utc_hour': hour,
            'utc_minute': minute,
            'local_day_of_week': day,
            'local_hour': hour,
            'local_minute': minute,
          });
        }
      }
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    }
    if (!mounted) return;
    await ref.refresh(postingTimesProvider(_id).future).catchError((_) => const <PostingTime>[]);
    if (!mounted) return;
    ref.invalidate(monthSlotsProvider);
    if (next == _wish) setState(() => _wish = null);
  }

  Future<void> _add(List<int> days) async {
    final at = await pickClock(context, title: context.t.addTime);
    if (at == null || !mounted) return;
    _change((week) {
      for (final day in days) {
        (week[day] ??= {}).add(at);
      }
    });
  }

  Future<void> _suggest() async {
    try {
      final workspace = await ref.read(workspaceProvider.future);
      await ref.read(apiProvider).post('/posting-schedules/suggest', {
        'workspace_id': workspace.id,
        'social_account_id': _id,
        'posts_per_day': 2,
        'replace': true,
      });
      ref
        ..invalidate(postingTimesProvider(_id))
        ..invalidate(monthSlotsProvider);
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    }
  }

  Future<void> _pause(bool on) async {
    setState(() => _switching = true);
    try {
      final answer = await withPlan(
        context,
        ref,
        () => ref.read(apiProvider).post('/accounts/$_id/queue/${on ? 'pause' : 'resume'}'),
      );
      ref.invalidate(pausedProvider);
      await ref.read(pausedProvider.future);
      postsChanged(ref);
      if (!mounted || on) return;
      final moved = answer['moved'] as int? ?? 0;
      say(context, moved > 0 ? context.t.resumedMoved(moved) : context.t.resumed);
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    } finally {
      if (mounted) setState(() => _switching = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, state = ref.watch(postingTimesProvider(_id));
    final mayEdit = ref.watch(workspaceProvider).value?.canConnect ?? false;
    final week = _wish ?? (state.hasValue ? _week(state.value!) : null);
    if (week == null) {
      return state.hasError
          ? TroubleBox(state.error!, onRetry: () => ref.invalidate(postingTimesProvider(_id)))
          : const Skeleton([200, 80]);
    }
    final first = context.firstWeekday, cards = groupDays(week, first);
    final free = [for (var i = 0; i < 7; i++) (first + i) % 7]
        .where((d) => week[d]?.isEmpty ?? true)
        .toList();
    final paused = ref.watch(pausedProvider).value?.contains(_id) ?? false;
    final zone = ref.watch(_zoneProvider(_id)).value ?? '';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 14,
      children: [
        if (cards.isEmpty)
          PmCard(
            child: Column(
              spacing: 8,
              children: [
                const IconTile('clock', size: 52),
                const SizedBox(height: 2),
                Text(t.noTimes, textAlign: TextAlign.center, style: Ty.head.on(context.c.ink)),
                Text(t.noTimesText, textAlign: TextAlign.center, style: Ty.sub.on(context.c.ink2)),
                if (mayEdit)
                  Wrap(
                    spacing: 8,
                    children: [
                      SmallButton(t.suggestTimes, kind: Kind.primary, onTap: _suggest),
                      SmallButton(t.addTime, onTap: () => _add(const [1, 2, 3, 4, 5])),
                    ],
                  ),
              ],
            ),
          ),
        for (final (days, times) in cards)
          _DaysCard(
            days: days,
            times: times,
            first: first,
            onDay: !mayEdit
                ? null
                : (day) => _change((week) => week[day] = days.contains(day) ? {} : times.toSet()),
            onRemove: !mayEdit
                ? null
                : (at) => _change((week) {
                    for (final day in days) {
                      week[day]!.remove(at);
                    }
                  }),
            onAdd: mayEdit ? () => _add(days) : null,
          ),
        if (mayEdit && cards.isNotEmpty && free.isNotEmpty)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: TextAction(t.otherDays, onTap: () => _add(free)),
          ),
        if (mayEdit)
          PmCard(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
            child: PmRow(
              icon: 'clock',
              title: t.pauseChannel,
              sub: t.pauseChannelSub,
              end: PmSwitch(paused, label: t.pauseChannel, onChanged: _switching ? null : _pause),
            ),
          ),
        if (zone.isNotEmpty) Hint('globe', t.timesZone(zone)),
      ],
    );
  }
}

/// The days on top, their times below.
class _DaysCard extends StatelessWidget {
  const _DaysCard({
    required this.days,
    required this.times,
    required this.first,
    required this.onDay,
    required this.onRemove,
    required this.onAdd,
  });

  final List<int> days, times;
  final int first;
  final ValueChanged<int>? onDay, onRemove;
  final VoidCallback? onAdd;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    // 2023 began on a Sunday.
    DateTime dayOf(int day) => DateTime(2023, 1, 1 + day);
    String clock(int at) => context.clock(DateTime(2023, 1, 1, at ~/ 60, at % 60));
    return PmCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              for (var i = 0; i < 7; i++)
                () {
                  final day = (first + i) % 7, on = days.contains(day);
                  return Semantics(
                    selected: on,
                    child: Press(
                      label: context.weekday(dayOf(day)),
                      onTap: onDay == null ? null : () => onDay!(day),
                      child: AnimatedContainer(
                        duration: Motion.tab,
                        width: 40,
                        height: 40,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: on ? c.brand : c.fill,
                        ),
                        child: Pop(
                          value: on,
                          child: Text(
                            context.weekdayLetter(dayOf(day)),
                            textScaler: TextScaler.noScaling,
                            style: Ty.subS.on(on ? Palette.onBrand : c.ink2),
                          ),
                        ),
                      ),
                    ),
                  );
                }(),
            ],
          ),
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 14),
            child: Divider(height: 1, thickness: 1, color: c.line),
          ),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (final (i, at) in times.indexed)
                Rise.pop(
                  key: ValueKey(at),
                  always: true,
                  order: i,
                  child: Container(
                    height: 44,
                    padding: EdgeInsetsDirectional.only(start: 16, end: onRemove == null ? 16 : 2),
                    decoration: BoxDecoration(
                      color: c.fill,
                      borderRadius: BorderRadius.circular(22),
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(clock(at), style: Ty.bodyS.on(c.ink)),
                        if (onRemove != null)
                          Press(
                            label: t.removeTime(clock(at)),
                            onTap: () => onRemove!(at),
                            child: SizedBox(
                              width: 36,
                              height: 44,
                              child: Center(child: PmIcon('x', size: 14, color: c.ink3)),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              if (onAdd != null)
                Press(
                  onTap: onAdd,
                  child: Container(
                    height: 44,
                    padding: const EdgeInsets.symmetric(horizontal: 14),
                    decoration: BoxDecoration(
                      color: c.soft,
                      borderRadius: BorderRadius.circular(22),
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      spacing: 8,
                      children: [
                        PmIcon('plus', size: 16, color: c.brandText),
                        Text(t.add, style: Ty.bodyS.on(c.brandText)),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
