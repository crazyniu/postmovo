import 'package:cupertino_ui/cupertino_ui.dart' show CupertinoPicker;
import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import 'controls.dart';
import 'parts.dart';
import 'tokens.dart';

/// One turning column of a time.
class Wheel extends StatelessWidget {
  const Wheel(
    this.hand, {
    super.key,
    required this.count,
    required this.text,
    required this.onTurn,
    this.flex = 2,
    this.loop = false,
  });

  final FixedExtentScrollController? hand;
  final int count, flex;
  final String Function(int) text;
  final VoidCallback onTurn;

  /// Goes round without an end, as hours and minutes do.
  final bool loop;

  @override
  Widget build(BuildContext context) => Expanded(
    flex: flex,
    child: CupertinoPicker.builder(
      scrollController: hand,
      itemExtent: 38,
      squeeze: 1.05,
      diameterRatio: 1.7,
      selectionOverlay: null,
      onSelectedItemChanged: (_) => onTurn(),
      childCount: loop ? null : count,
      itemBuilder: (_, i) => Center(
        child: Text(text(loop ? i % count : i), maxLines: 1, style: Ty.head.on(context.c.ink)),
      ),
    ),
  );
}

/// The wheels side by side with the plate that marks what is chosen.
class Wheels extends StatelessWidget {
  const Wheels(this.wheels, {super.key, this.quiet = false});

  final List<Widget> wheels;
  final bool quiet;

  @override
  Widget build(BuildContext context) => SizedBox(
    height: 176,
    child: Stack(
      alignment: Alignment.center,
      children: [
        Container(
          height: 44,
          decoration: BoxDecoration(
            color: context.c.fill.withValues(alpha: quiet ? .4 : 1),
            borderRadius: BorderRadius.circular(Radii.m),
          ),
        ),
        AnimatedOpacity(
          duration: Motion.tab,
          opacity: quiet ? .35 : 1,
          child: Row(children: wheels),
        ),
      ],
    ),
  );
}

String halfOfDay(BuildContext context, int half) => DateFormat(
  'a',
  Localizations.localeOf(context).toString(),
).format(DateTime(2026, 1, 1, half * 12));

/// A time of day, as minutes after midnight.
Future<int?> pickClock(BuildContext context, {required String title, int at = 9 * 60}) =>
    showSheet<int>(context, (_) => _ClockSheet(title, at));

class _ClockSheet extends StatefulWidget {
  const _ClockSheet(this.title, this.at);

  final String title;
  final int at;

  @override
  State<_ClockSheet> createState() => _ClockSheetState();
}

class _ClockSheetState extends State<_ClockSheet> {
  late final bool _long = MediaQuery.alwaysUse24HourFormatOf(context);
  late final _hour = FixedExtentScrollController(initialItem: widget.at ~/ 60 % (_long ? 24 : 12));
  late final _minute = FixedExtentScrollController(initialItem: widget.at % 60 ~/ 5);
  late final _half = FixedExtentScrollController(initialItem: widget.at ~/ 720);

  @override
  void dispose() {
    _hour.dispose();
    _minute.dispose();
    _half.dispose();
    super.dispose();
  }

  void _done() {
    final hours = _long
        ? _hour.selectedItem % 24
        : _hour.selectedItem % 12 + 12 * _half.selectedItem;
    Navigator.of(context).pop(hours * 60 + _minute.selectedItem % 12 * 5);
  }

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      SheetTitle(widget.title),
      Wheels([
        Wheel(
          _hour,
          count: _long ? 24 : 12,
          loop: true,
          onTurn: () {},
          text: (i) => _long ? '$i'.padLeft(2, '0') : '${i == 0 ? 12 : i}',
        ),
        Wheel(
          _minute,
          count: 12,
          loop: true,
          onTurn: () {},
          text: (i) => '${i * 5}'.padLeft(2, '0'),
        ),
        if (!_long) Wheel(_half, count: 2, onTurn: () {}, text: (i) => halfOfDay(context, i)),
      ]),
      const SizedBox(height: 14),
      BigButton(context.t.add, onTap: _done),
    ],
  );
}
