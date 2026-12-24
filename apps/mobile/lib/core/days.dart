import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import '../ui/tokens.dart';

extension DayMath on DateTime {
  /// Midnight of this day.
  DateTime get day0 => DateTime(year, month, day);
  DateTime get month1 => DateTime(year, month);

  /// Calendar days, not 24 hours: right on the days the clocks change.
  DateTime plusDays(int n) => DateTime(year, month, day + n, hour, minute);
  DateTime plusMonths(int n) => DateTime(year, month + n);
  bool sameDay(DateTime other) => year == other.year && month == other.month && day == other.day;
  String get iso => toUtc().toIso8601String();
}

extension DayWords on BuildContext {
  String get _tongue => Localizations.localeOf(this).toString();

  String clock(DateTime at) => MediaQuery.alwaysUse24HourFormatOf(this)
      ? DateFormat.Hm(_tongue).format(at)
      : DateFormat.jm(_tongue).format(at);
  String weekday(DateTime at) => DateFormat.EEEE(_tongue).format(at);
  String weekdayLetter(DateTime at) => DateFormat.EEEEE(_tongue).format(at);
  String dayMonth(DateTime at) => DateFormat.MMMMd(_tongue).format(at);
  String shortDate(DateTime at) => DateFormat.MMMd(_tongue).format(at);
  String shortDay(DateTime at) => DateFormat.MMMEd(_tongue).format(at);
  String fullDay(DateTime at) => DateFormat.MMMMEEEEd(_tongue).format(at);
  String monthName(DateTime at) => at.year == DateTime.now().year
      ? DateFormat.MMMM(_tongue).format(at)
      : DateFormat.yMMMM(_tongue).format(at);

  /// 0 is Sunday, as the country of the phone starts its week.
  int get firstWeekday => MaterialLocalizations.of(this).firstDayOfWeekIndex;

  DateTime weekStart(DateTime at) => at.day0.plusDays(-((at.weekday - firstWeekday) % 7));

  /// "Today", "Tomorrow", "Yesterday" or the date.
  String dayWord(DateTime at) {
    final now = DateTime.now();
    if (at.sameDay(now)) return t.today;
    if (at.sameDay(now.plusDays(1))) return t.tomorrow;
    if (at.sameDay(now.plusDays(-1))) return t.yesterday;
    return shortDay(at);
  }

  String dayAndTime(DateTime at) => t.dayAtTime(dayWord(at), clock(at));

  /// "in 1 h 10 min", "in 3 days", "20 min ago".
  String fromNow(DateTime at) {
    final gap = at.difference(DateTime.now()), size = gap.abs();
    final String words;
    if (size.inMinutes < 1) {
      return t.now;
    } else if (size.inMinutes < 60) {
      words = t.minutes(size.inMinutes);
    } else if (size.inHours < 24) {
      final rest = size.inMinutes % 60;
      words = size.inHours < 6 && rest > 0
          ? '${t.hours(size.inHours)} ${t.minutes(rest)}'
          : t.hours((size.inMinutes / 60).round());
    } else {
      words = t.days(size.inDays);
    }
    return gap.isNegative ? t.ago(words) : t.inTime(words);
  }

  /// "12 min", "3 h", "Wed", "Dec 4": short, for lists.
  String since(DateTime at) {
    final gap = DateTime.now().difference(at);
    if (gap.inMinutes < 1) return t.now;
    if (gap.inMinutes < 60) return t.minutes(gap.inMinutes);
    if (gap.inHours < 24) return t.hours(gap.inHours);
    return gap.inDays < 7 ? DateFormat.E(_tongue).format(at) : shortDate(at);
  }
}
