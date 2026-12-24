import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/tokens.dart';
import 'post_card.dart';

/// The week strip that grows into the month: pull it down, or tap the title.
class CalendarBox extends StatelessWidget {
  const CalendarBox({
    super.key,
    required this.day,
    required this.month,
    required this.posts,
    required this.onDay,
    required this.onMonth,
  });

  final DateTime day;
  final bool month;
  final List<Post> posts;
  final ValueChanged<DateTime> onDay;
  final ValueChanged<bool> onMonth;

  void _turn(int step) {
    HapticFeedback.selectionClick();
    if (!month) return onDay(day.plusDays(7 * step));
    final next = day.month1.plusMonths(step), now = DateTime.now();
    onDay(next.year == now.year && next.month == now.month ? now.day0 : next);
  }

  @override
  Widget build(BuildContext context) {
    final turn = Directionality.of(context) == TextDirection.rtl ? -1 : 1;
    return GestureDetector(
      onHorizontalDragEnd: (d) {
        final v = d.primaryVelocity ?? 0;
        if (v.abs() > 200) _turn(v < 0 ? turn : -turn);
      },
      child: Column(
        children: [
          AnimatedSize(
            duration: context.calm
                ? const Duration(milliseconds: 1)
                : const Duration(milliseconds: 420),
            curve: Motion.glide,
            alignment: Alignment.topCenter,
            child: AnimatedSwitcher(
              duration: context.calm ? Duration.zero : const Duration(milliseconds: 300),
              reverseDuration: context.calm ? Duration.zero : const Duration(milliseconds: 140),
              layoutBuilder: (now, before) => Stack(
                clipBehavior: Clip.none,
                children: [
                  for (final old in before) Positioned(left: 0, right: 0, top: 0, child: old),
                  ?now,
                ],
              ),
              child: month
                  ? Turn(
                      key: const ValueKey(true),
                      page: day.year * 12 + day.month,
                      by: 44,
                      child: _Month(day: day, posts: posts, onDay: onDay),
                    )
                  : Turn(
                      key: const ValueKey(false),
                      page: context.weekStart(day).difference(DateTime(2020)).inDays,
                      by: 44,
                      child: _Week(day: day, posts: posts, onDay: onDay),
                    ),
            ),
          ),
          Semantics(
            button: true,
            label: month ? context.t.showWeek : context.t.showMonth,
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: () => onMonth(!month),
              onVerticalDragEnd: (d) {
                final v = d.primaryVelocity ?? 0;
                if (v.abs() > 60) onMonth(v > 0);
              },
              child: SizedBox(
                height: 20,
                width: 120,
                child: Center(
                  child: Container(
                    width: 38,
                    height: 5,
                    decoration: BoxDecoration(
                      color: context.c.ink3.withValues(alpha: .35),
                      borderRadius: BorderRadius.circular(3),
                    ),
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

class _Week extends StatelessWidget {
  const _Week({required this.day, required this.posts, required this.onDay});

  final DateTime day;
  final List<Post> posts;
  final ValueChanged<DateTime> onDay;

  @override
  Widget build(BuildContext context) {
    final c = context.c, start = context.weekStart(day), today = DateTime.now().day0;
    final chosen = [
      for (var i = 0; i < 7; i++)
        if (start.plusDays(i).sameDay(day)) i,
    ].first;
    return Stack(
      children: [
        // One dark plate that glides from day to day.
        Positioned.fill(
          child: AnimatedAlign(
            duration: context.calm ? Duration.zero : const Duration(milliseconds: 360),
            curve: Motion.glide,
            alignment: AlignmentDirectional(-1 + chosen / 3, 0),
            child: FractionallySizedBox(
              widthFactor: 1 / 7,
              child: Center(
                child: Container(
                  width: 46,
                  height: 70,
                  decoration: BoxDecoration(
                    color: c.solid,
                    borderRadius: BorderRadius.circular(23),
                  ),
                ),
              ),
            ),
          ),
        ),
        Row(
          children: [
            for (var i = 0; i < 7; i++)
              Expanded(
                child: () {
                  final d = start.plusDays(i), on = d.sameDay(day), past = d.isBefore(today);
                  final n = posts.where((p) => p.at!.sameDay(d)).length;
                  return Semantics(
                    selected: on,
                    button: true,
                    label: '${context.fullDay(d)}, ${context.t.postCount(n)}',
                    excludeSemantics: true,
                    child: Press(
                      onTap: () {
                        HapticFeedback.selectionClick();
                        onDay(d);
                      },
                      child: Center(
                        child: SizedBox(
                          width: 46,
                          height: 70,
                          child: Column(
                            mainAxisAlignment: MainAxisAlignment.center,
                            spacing: 3,
                            children: [
                              AnimatedDefaultTextStyle(
                                duration: Motion.tab,
                                style: Ty.cap.on(on ? c.onSolid.withValues(alpha: .7) : c.ink3),
                                child: Text(context.weekdayLetter(d)),
                              ),
                              AnimatedDefaultTextStyle(
                                duration: Motion.tab,
                                style: Ty.head.on(
                                  on
                                      ? c.onSolid
                                      : d.sameDay(today)
                                      ? c.brandText
                                      : past
                                      ? c.ink3
                                      : c.ink,
                                ),
                                child: Text('${d.day}'),
                              ),
                              SizedBox(
                                height: 5,
                                child: Row(
                                  mainAxisSize: MainAxisSize.min,
                                  spacing: 3,
                                  children: [
                                    for (var k = 0; k < n.clamp(0, 3); k++)
                                      AnimatedContainer(
                                        duration: Motion.tab,
                                        width: 5,
                                        height: 5,
                                        decoration: BoxDecoration(
                                          shape: BoxShape.circle,
                                          color: on
                                              ? c.trail
                                              : past
                                              ? c.ink3
                                              : c.brandText,
                                        ),
                                      ),
                                  ],
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                  );
                }(),
              ),
          ],
        ),
      ],
    );
  }
}

class _Month extends StatelessWidget {
  const _Month({required this.day, required this.posts, required this.onDay});

  final DateTime day;
  final List<Post> posts;
  final ValueChanged<DateTime> onDay;

  @override
  Widget build(BuildContext context) {
    final c = context.c, first = day.month1, start = context.weekStart(first);
    final weeks = ((first.plusMonths(1).difference(start).inHours + 12) ~/ 24 / 7).ceil();
    return Column(
      spacing: 2,
      children: [
        Row(
          children: [
            for (var i = 0; i < 7; i++)
              Expanded(
                child: Center(
                  child: Text(context.weekdayLetter(start.plusDays(i)), style: Ty.cap.on(c.ink3)),
                ),
              ),
          ],
        ),
        const SizedBox(height: 4),
        for (var w = 0; w < weeks; w++)
          Rise(
            order: w,
            dy: 10,
            child: Row(
              children: [
                for (var i = 0; i < 7; i++)
                  Expanded(
                    child: _cell(
                      context,
                      start.plusDays(w * 7 + i),
                      _filled(start.plusDays(w * 7)),
                    ),
                  ),
              ],
            ),
          ),
      ],
    );
  }

  /// Weeks without a post stay low, so that the day below the month is in view.
  bool _filled(DateTime week) {
    final end = week.plusDays(7);
    return posts.any(
      (p) => p.at!.month == day.month && !p.at!.isBefore(week) && p.at!.isBefore(end),
    );
  }

  Widget _cell(BuildContext context, DateTime d, bool filled) {
    final height = filled ? 74.0 : 36.0;
    if (d.month != day.month) return SizedBox(height: height);
    final c = context.c, today = DateTime.now().day0;
    final own = posts.where((p) => p.at!.sameDay(d)).toList(), on = d.sameDay(day);
    final lead = own.where((p) => p.cover != null).firstOrNull ?? own.firstOrNull;
    return Semantics(
      selected: on,
      button: true,
      label: '${context.fullDay(d)}, ${context.t.postCount(own.length)}',
      excludeSemantics: true,
      child: Press(
        onTap: () {
          HapticFeedback.selectionClick();
          onDay(d);
        },
        child: Opacity(
          opacity: d.isBefore(today) && !on ? .6 : 1,
          child: SizedBox(
            height: height,
            child: Column(
              children: [
                AnimatedContainer(
                  duration: Motion.tab,
                  height: 20,
                  constraints: const BoxConstraints(minWidth: 24),
                  alignment: Alignment.center,
                  margin: const EdgeInsets.symmetric(horizontal: 6),
                  decoration: BoxDecoration(
                    color: on ? c.solid : c.solid.withValues(alpha: 0),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Text(
                    '${d.day}',
                    textScaler: TextScaler.noScaling,
                    style: Ty.capS.on(
                      on
                          ? c.onSolid
                          : d.sameDay(today)
                          ? c.brandText
                          : own.isEmpty
                          ? c.ink3
                          : c.ink,
                    ),
                  ),
                ),
                const SizedBox(height: 2),
                if (lead != null)
                  LayoutBuilder(
                    builder: (context, box) {
                      final size = (box.maxWidth - 4).clamp(0.0, 46.0);
                      return SizedBox(
                        width: size,
                        height: size,
                        child: Stack(
                          clipBehavior: Clip.none,
                          children: [
                            lead.cover == null
                                ? Container(
                                    width: size,
                                    height: size,
                                    padding: const EdgeInsets.fromLTRB(6, 6, 4, 4),
                                    decoration: BoxDecoration(
                                      color: c.soft,
                                      borderRadius: BorderRadius.circular(13),
                                    ),
                                    child: Text(
                                      lead.text,
                                      maxLines: 2,
                                      overflow: TextOverflow.ellipsis,
                                      textScaler: TextScaler.noScaling,
                                      style: Ty.tiny.on(c.brandText),
                                    ),
                                  )
                                : Cover(lead.cover!, size: size),
                            PositionedDirectional(
                              end: -1,
                              bottom: -1,
                              child: own.length > 1
                                  ? Container(
                                      height: 18,
                                      constraints: const BoxConstraints(minWidth: 18),
                                      alignment: Alignment.center,
                                      padding: const EdgeInsets.symmetric(horizontal: 4),
                                      decoration: BoxDecoration(
                                        color: c.solid,
                                        borderRadius: BorderRadius.circular(6),
                                      ),
                                      child: Text(
                                        '${own.length}',
                                        textScaler: TextScaler.noScaling,
                                        style: Ty.tiny.on(c.onSolid),
                                      ),
                                    )
                                  : NetworkMark(lead.platforms.firstOrNull ?? '', size: 18),
                            ),
                          ],
                        ),
                      );
                    },
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
