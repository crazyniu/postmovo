import 'package:cupertino_ui/cupertino_ui.dart' show CupertinoPicker;
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../posts/posts_data.dart';

/// Null [at] means right away.
class TimeChoice {
  const TimeChoice(this.at);

  final DateTime? at;
}

/// The free times of these channels from now on, earliest first.
final nextSlotsProvider = Provider.family<List<DateTime>, String>((ref, channelKey) {
  final only = channelKey.isEmpty ? const <String>{} : channelKey.split(',').toSet();
  final now = DateTime.now();
  final slots = <Slot>[
    ...?ref.watch(monthSlotsProvider(now.month1)).value,
    ...?ref.watch(monthSlotsProvider(now.month1.plusMonths(1))).value,
  ];
  return {
    for (final s in slots)
      if (s.at.isAfter(now) && (only.isEmpty || s.channelIds.any(only.contains))) s.at,
  }.toList()..sort();
});

/// "When should it go out?" with three quick ways and the wheels.
Future<TimeChoice?> pickTime(
  BuildContext context, {
  DateTime? at,
  List<String> channelIds = const [],
  bool moving = false,
}) => showSheet<TimeChoice>(
  context,
  (_) => _TimeSheet(at: at, channelKey: channelIds.join(','), moving: moving),
);

class _TimeSheet extends ConsumerStatefulWidget {
  const _TimeSheet({required this.at, required this.channelKey, required this.moving});

  final DateTime? at;
  final String channelKey;
  final bool moving;

  @override
  ConsumerState<_TimeSheet> createState() => _TimeSheetState();
}

class _TimeSheetState extends ConsumerState<_TimeSheet> {
  static const _days = 730;
  final _first = DateTime.now().day0;
  late DateTime _at;
  bool _now = false;
  FixedExtentScrollController? _day, _hour, _minute, _half;

  bool get _long => MediaQuery.alwaysUse24HourFormatOf(context);

  /// The next five minutes at least a few minutes away.
  static DateTime _round(DateTime t) =>
      DateTime(t.year, t.month, t.day, t.hour, (t.minute / 5).ceil() * 5);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_day != null) return;
    final slots = ref.read(nextSlotsProvider(widget.channelKey));
    final wish = widget.at ?? slots.firstOrNull ?? DateTime.now().add(const Duration(hours: 1));
    _at = _round(wish.isAfter(DateTime.now()) ? wish : DateTime.now().add(const Duration(minutes: 10)));
    _day = FixedExtentScrollController(initialItem: _dayIndex(_at));
    _hour = FixedExtentScrollController(initialItem: _long ? _at.hour : _at.hour % 12);
    _minute = FixedExtentScrollController(initialItem: _at.minute ~/ 5);
    _half = FixedExtentScrollController(initialItem: _at.hour ~/ 12);
  }

  @override
  void dispose() {
    for (final wheel in [_day, _hour, _minute, _half]) {
      wheel?.dispose();
    }
    super.dispose();
  }

  // Half a day of slack: a day has 23 or 25 hours when the clocks change.
  int _dayIndex(DateTime at) => (at.day0.difference(_first).inHours + 12) ~/ 24;

  void _read() {
    final day = _first.plusDays(_day!.selectedItem);
    var hour = _hour!.selectedItem % (_long ? 24 : 12);
    if (!_long) hour += 12 * _half!.selectedItem;
    setState(() {
      _now = false;
      _at = DateTime(day.year, day.month, day.day, hour, _minute!.selectedItem % 12 * 5);
    });
  }

  void _jump(DateTime at) {
    HapticFeedback.selectionClick();
    final to = _round(at);
    void turn(FixedExtentScrollController wheel, int item) => context.calm
        ? wheel.jumpToItem(item)
        : wheel.animateToItem(item, duration: Motion.push, curve: Motion.settle);
    turn(_day!, _dayIndex(to));
    final hours = _long ? 24 : 12;
    turn(_hour!, _hour!.selectedItem - _hour!.selectedItem % hours + to.hour % hours);
    turn(_minute!, _minute!.selectedItem - _minute!.selectedItem % 12 + to.minute ~/ 5);
    if (!_long) turn(_half!, to.hour ~/ 12);
    setState(() {
      _now = false;
      _at = to;
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, now = DateTime.now();
    final slots = ref.watch(nextSlotsProvider(widget.channelKey));
    final next = slots.firstOrNull, tomorrow = now.day0.plusDays(1);
    final early = slots.where((s) => !s.isBefore(tomorrow)).firstOrNull ?? tomorrow.add(const Duration(hours: 9));
    final past = !_now && _at.isBefore(now);

    Widget quick(String title, String sub, bool on, VoidCallback onTap) => Expanded(
      child: Press(
        onTap: onTap,
        child: AnimatedContainer(
          duration: Motion.tab,
          height: 70,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          alignment: AlignmentDirectional.centerStart,
          decoration: BoxDecoration(
            color: on ? c.soft : c.fill,
            borderRadius: BorderRadius.circular(Radii.l),
            border: Border.all(color: on ? c.brand : c.fill, width: 2),
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 1,
            children: [
              FittedBox(fit: BoxFit.scaleDown, child: Text(title, style: Ty.subS.on(on ? c.brandText : c.ink))),
              FittedBox(fit: BoxFit.scaleDown, child: Text(sub, style: Ty.sub.on(on ? c.brandText : c.ink2))),
            ],
          ),
        ),
      ),
    );

    Widget wheel(FixedExtentScrollController? hand, int flex, int? count, String Function(int) text, {bool loop = false}) =>
        Expanded(
          flex: flex,
          child: CupertinoPicker.builder(
            scrollController: hand,
            itemExtent: 38,
            squeeze: 1.05,
            diameterRatio: 1.7,
            selectionOverlay: null,
            onSelectedItemChanged: (_) => _read(),
            childCount: loop ? null : count,
            itemBuilder: (_, i) => Center(
              child: Text(text(loop ? i % count! : i), maxLines: 1, style: Ty.head.on(c.ink)),
            ),
          ),
        );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(t.whenTitle),
        Row(
          spacing: 8,
          children: [
            quick(t.nowTitle, t.rightAway, _now, () {
              HapticFeedback.selectionClick();
              setState(() => _now = true);
            }),
            if (next != null)
              quick(
                t.nextSlot,
                '${context.dayWord(next)} ${context.clock(next)}',
                !_now && _at.isAtSameMomentAs(_round(next)),
                () => _jump(next),
              ),
            quick(
              t.tomorrow,
              context.clock(early),
              !_now && _at.isAtSameMomentAs(_round(early)) && early != next,
              () => _jump(early),
            ),
          ],
        ),
        const SizedBox(height: 10),
        SizedBox(
          height: 176,
          child: Stack(
            alignment: Alignment.center,
            children: [
              Container(
                height: 44,
                decoration: BoxDecoration(
                  color: _now ? c.fill.withValues(alpha: .4) : c.fill,
                  borderRadius: BorderRadius.circular(Radii.m),
                ),
              ),
              AnimatedOpacity(
                duration: Motion.tab,
                opacity: _now ? .35 : 1,
                child: Row(
                  children: [
                    wheel(_day, 5, _days, (i) => context.dayWord(_first.plusDays(i))),
                    wheel(_hour, 2, _long ? 24 : 12, (i) {
                      return _long ? '$i'.padLeft(2, '0') : '${i == 0 ? 12 : i}';
                    }, loop: true),
                    wheel(_minute, 2, 12, (i) => '${i * 5}'.padLeft(2, '0'), loop: true),
                    if (!_long)
                      wheel(_half, 2, 2, (i) {
                        return DateFormat('a', Localizations.localeOf(context).toString()).format(DateTime(2026, 1, 1, i * 12));
                      }),
                  ],
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: 14),
        BigButton(
          _now
              ? t.postNow
              : past
              ? t.timePassed
              : widget.moving
              ? t.moveTo(context.dayAndTime(_at))
              : t.scheduleFor(context.dayAndTime(_at)),
          onTap: past ? null : () => Navigator.of(context).pop(TimeChoice(_now ? null : _at)),
        ),
        const SizedBox(height: 10),
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          spacing: 6,
          children: [
            PmIcon('globe', size: 13, color: c.ink3),
            Text(t.phoneTime(_zone(now)), style: Ty.cap.on(c.ink3)),
          ],
        ),
      ],
    );
  }

  static String _zone(DateTime now) {
    final gap = now.timeZoneOffset, rest = gap.inMinutes.abs() % 60;
    return 'GMT${gap.isNegative ? '−' : '+'}${gap.inHours.abs()}${rest == 0 ? '' : ':${'$rest'.padLeft(2, '0')}'}';
  }
}
