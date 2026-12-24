import 'dart:math';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/shell.dart';
import '../../ui/tab_header.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import '../posts/post_page.dart';

enum Range { week, month, thisMonth }

/// A number and how it moved against the time before.
class Figure {
  Figure(Json? j)
    : value = j?['value'] as int? ?? 0,
      delta = j?['delta'] as int?,
      known = (j?['measured'] as int? ?? 0) > 0;

  final int value;
  final int? delta;
  final bool known;

  /// Null when there was nothing before to compare with.
  int? get percent {
    final d = delta, before = d == null ? 0 : value - d;
    return d == null || before <= 0 ? null : (d / before * 100).round();
  }
}

class Insights {
  Insights(this.raw);

  final Json raw;

  Json get _sum => raw['summary'] as Json? ?? const {};
  Figure get views => Figure(_sum['visibility'] as Json?);
  Figure get reactions => Figure(_sum['engagement'] as Json?);
  Figure get followers => Figure(_sum['followers'] as Json?);
  int get posts => _sum['published'] as int? ?? 0;
  bool get empty => !views.known && !reactions.known;

  late final List<(DateTime, int)> trend = [
    for (final p in (((raw['trends'] as Json?)?['visibility'] as List?) ?? const []).cast<Json>())
      (DateTime.parse(p['date'] as String), p['value'] as int),
  ];

  late final List<Json> channels = [...(raw['performance'] as List? ?? const []).cast<Json>()]
    ..sort(
      (a, b) =>
          Figure(b['visibility'] as Json?).value.compareTo(Figure(a['visibility'] as Json?).value),
    );

  Json? get best => (raw['highlights'] as List? ?? const [])
      .cast<Json>()
      .where((h) => h['visibility'] != null)
      .firstOrNull;
}

final insightsProvider = FutureProvider.family<Insights, Range>((ref, range) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final now = DateTime.now(), day = DateFormat('yyyy-MM-dd');
  return Insights(
    await ref.watch(apiProvider).get('/analytics', {
      'workspace_id': workspace.id,
      'sort': 'visibility',
      'limit': 1,
      ...switch (range) {
        Range.week => {'days': 7},
        Range.month => {'days': 30},
        Range.thisMonth => {'from': day.format(now.month1), 'to': day.format(now)},
      },
    }),
  );
});

/// The few numbers one looks at on a phone.
class InsightsPage extends ConsumerStatefulWidget {
  const InsightsPage({super.key});

  @override
  ConsumerState<InsightsPage> createState() => _InsightsPageState();
}

class _InsightsPageState extends ConsumerState<InsightsPage> {
  Range _range = Range.week;

  @override
  Widget build(BuildContext context) {
    final t = context.t, state = ref.watch(insightsProvider(_range)), data = state.value;
    final now = DateTime.now();
    final from = switch (_range) {
      Range.week => now.plusDays(-6),
      Range.month => now.plusDays(-29),
      Range.thisMonth => now.month1,
    };
    return SafeArea(
      bottom: false,
      child: Column(
        children: [
          TabHeader(
            title: t.tabInsights,
            sub: '${context.shortDate(from)} – ${context.shortDate(now)}',
          ),
          Expanded(
            child: PullToRefresh(
              onRefresh: () => ref.refresh(insightsProvider(_range).future),
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(parent: BouncingScrollPhysics()),
                padding: EdgeInsets.fromLTRB(20, 8, 20, barSpace(context) + 16),
                children: [
                  Segments(
                    [t.lastDays(7), t.lastDays(30), t.thisMonth],
                    index: _range.index,
                    onChanged: (i) => setState(() => _range = Range.values[i]),
                  ),
                  const SizedBox(height: 14),
                  if (data == null)
                    state.hasError
                        ? TroubleBox(
                            state.error!,
                            onRetry: () => ref.invalidate(insightsProvider(_range)),
                          )
                        : const Skeleton([260, 96, 130])
                  else if (data.empty)
                    EmptyBox(
                      icon: 'chart-no-axes-column',
                      title: t.noNumbers,
                      text: t.noNumbersText,
                    )
                  else
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: risen([
                        _Views(data, key: ValueKey(_range)),
                        const SizedBox(height: 10),
                        IntrinsicHeight(
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            spacing: 10,
                            children: [
                              _Stat(
                                t.reactions,
                                data.reactions.value,
                                percent: data.reactions.percent,
                              ),
                              _Stat(t.postsOut, data.posts),
                              _Stat(
                                t.followers,
                                data.followers.value,
                                known: data.followers.known,
                                gain: data.followers.delta,
                              ),
                            ],
                          ),
                        ),
                        if (data.channels.length > 1) ...[
                          const SizedBox(height: 10),
                          _Channels(data.channels),
                        ],
                        if (data.best != null) ...[const SizedBox(height: 10), _Best(data.best!)],
                        const SizedBox(height: 18),
                        Text(
                          t.moreOnWeb,
                          textAlign: TextAlign.center,
                          style: Ty.cap.on(context.c.ink3),
                        ),
                      ]),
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

String _signed(int n) => n > 0 ? '+$n' : '$n'.replaceFirst('-', '−');

extension on BuildContext {
  String number(int n) =>
      NumberFormat.decimalPattern(Localizations.localeOf(this).toString()).format(n);
  String compact(int n) => n < 10000
      ? number(n)
      : NumberFormat.compact(locale: Localizations.localeOf(this).toString()).format(n);
}

/// The big number counts up while the line draws itself; a finger on the line reads single days.
class _Views extends StatefulWidget {
  const _Views(this.data, {super.key});

  final Insights data;

  @override
  State<_Views> createState() => _ViewsState();
}

class _ViewsState extends State<_Views> with SingleTickerProviderStateMixin {
  late final _draw = AnimationController(vsync: this, duration: const Duration(milliseconds: 900));
  int? _touched;
  bool _started = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    // Waits until the tab is looked at.
    if (_started || !TickerMode.valuesOf(context).enabled) return;
    _started = true;
    context.calm ? _draw.value = 1 : _draw.forward();
  }

  @override
  void dispose() {
    _draw.dispose();
    super.dispose();
  }

  void _touch(double x, double width) {
    final n = widget.data.trend.length;
    if (n < 2) return;
    final i = (x / width * (n - 1)).round().clamp(0, n - 1);
    if (i == _touched) return;
    HapticFeedback.selectionClick();
    setState(() => _touched = i);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, data = widget.data, points = data.trend, i = _touched;
    final percent = data.views.percent;
    return PmCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    AnimatedBuilder(
                      animation: _draw,
                      builder: (context, _) => Text(
                        context.number(
                          i != null
                              ? points[i].$2
                              : (data.views.value *
                                        Curves.easeOutCubic.transform(min(_draw.value * 1.28, 1)))
                                    .round(),
                        ),
                        style: Ty.num.on(c.ink),
                      ),
                    ),
                    Text(
                      i == null ? t.views : '${t.views}, ${context.shortDay(points[i].$1)}',
                      style: Ty.sub.on(c.ink3),
                    ),
                  ],
                ),
              ),
              if (percent != null && i == null)
                Pill(
                  percent >= 0 ? t.percentUp(percent) : t.percentDown(-percent),
                  icon: percent >= 0 ? 'arrow-up-right' : null,
                  color: percent >= 0 ? c.ok : c.bad,
                  ground: percent >= 0 ? c.okSoft : c.badSoft,
                ),
            ],
          ),
          if (points.length > 1) ...[
            const SizedBox(height: 12),
            LayoutBuilder(
              builder: (context, box) => Semantics(
                label: [for (final (day, n) in points) '${context.shortDate(day)} $n'].join(', '),
                child: GestureDetector(
                  onHorizontalDragStart: (d) => _touch(d.localPosition.dx, box.maxWidth),
                  onHorizontalDragUpdate: (d) => _touch(d.localPosition.dx, box.maxWidth),
                  onHorizontalDragEnd: (_) => setState(() => _touched = null),
                  onHorizontalDragCancel: () => setState(() => _touched = null),
                  onTapDown: (d) => _touch(d.localPosition.dx, box.maxWidth),
                  onTapUp: (_) => setState(() => _touched = null),
                  child: AnimatedBuilder(
                    animation: _draw,
                    builder: (_, _) => CustomPaint(
                      size: Size(box.maxWidth, 124),
                      painter: _Line([for (final (_, n) in points) n], _draw.value, c, touched: i),
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(height: 10),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                for (final day in _marks(points))
                  Text(
                    points.length <= 8
                        ? DateFormat.E(Localizations.localeOf(context).toString()).format(day)
                        : context.shortDate(day),
                    style: Ty.cap.on(c.ink3),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }

  static List<DateTime> _marks(List<(DateTime, int)> points) {
    if (points.length <= 8) return [for (final (day, _) in points) day];
    return [for (var i = 0; i < 5; i++) points[(i * (points.length - 1) / 4).round()].$1];
  }
}

class _Line extends CustomPainter {
  const _Line(this.values, this.drawn, this.c, {this.touched});

  final List<int> values;
  final double drawn;
  final Palette c;
  final int? touched;

  @override
  void paint(Canvas canvas, Size size) {
    final top = max(values.reduce(max), 1), w = size.width, h = size.height;
    Offset at(int i) => Offset(w * i / (values.length - 1), h - 4 - (h - 14) * values[i] / top);
    final grid = Paint()
      ..color = c.line
      ..strokeWidth = 1;
    for (final y in [.1, .5, .9]) {
      canvas.drawLine(Offset(0, h * y), Offset(w, h * y), grid);
    }
    final line = Path()..moveTo(at(0).dx, at(0).dy);
    for (var i = 1; i < values.length; i++) {
      final a = at(i - 1), b = at(i), mid = (a.dx + b.dx) / 2;
      line.cubicTo(mid, a.dy, mid, b.dy, b.dx, b.dy);
    }
    final reach = Curves.easeInOutCubic.transform(drawn) * w;
    canvas
      ..save()
      ..clipRect(Rect.fromLTRB(-4, -8, reach + (drawn == 1 ? 8 : 0), h));
    final area = Path.from(line)
      ..lineTo(w, h)
      ..lineTo(0, h)
      ..close();
    canvas
      ..drawPath(area, Paint()..color = c.brand.withValues(alpha: c.dark ? .28 : .14))
      ..drawPath(
        line,
        Paint()
          ..color = c.brandText
          ..style = PaintingStyle.stroke
          ..strokeWidth = 3
          ..strokeCap = StrokeCap.round,
      )
      ..restore();
    // The point at the end swells in when the line has arrived.
    final dot = touched ?? (drawn > .8 ? values.length - 1 : null);
    if (dot == null) return;
    final swell = touched != null ? 1.0 : Motion.spring.transform((drawn - .8) / .2);
    if (touched != null) {
      canvas.drawLine(Offset(at(dot).dx, 0), Offset(at(dot).dx, h), grid..color = c.ink3);
    }
    canvas
      ..drawCircle(at(dot), 7 * swell, Paint()..color = c.card)
      ..drawCircle(at(dot), 4.5 * swell, Paint()..color = c.brandText);
  }

  @override
  bool shouldRepaint(_Line old) =>
      old.drawn != drawn || old.touched != touched || old.values != values || old.c != c;
}

class _Stat extends StatelessWidget {
  const _Stat(this.name, this.value, {this.percent, this.gain, this.known = true});

  final String name;
  final int value;
  final int? percent, gain;
  final bool known;

  @override
  Widget build(BuildContext context) {
    final c = context.c, change = percent ?? gain;
    return Expanded(
      child: PmCard(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            FittedBox(
              fit: BoxFit.scaleDown,
              child: known
                  ? CountUp(
                      value.toDouble(),
                      builder: (context, now) =>
                          Text(context.compact(now.round()), style: Ty.numS.on(c.ink)),
                    )
                  : Text('–', style: Ty.numS.on(c.ink)),
            ),
            FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(name, style: Ty.sub.on(c.ink3)),
            ),
            if (known && change != null && change != 0)
              Text(
                '${_signed(change)}${percent != null ? '%' : ''}',
                style: Ty.capS.on(change > 0 ? c.ok : c.bad),
              ),
          ],
        ),
      ),
    );
  }
}

class _Channels extends StatelessWidget {
  const _Channels(this.rows);

  final List<Json> rows;

  @override
  Widget build(BuildContext context) {
    final c = context.c, top = max(Figure(rows.first['visibility'] as Json?).value, 1);
    final compared = rows.any((r) => Figure(r['visibility'] as Json?).percent != null);
    return PmCard(
      child: Column(
        spacing: 14,
        children: [
          for (final row in rows)
            () {
              final views = Figure(row['visibility'] as Json?), percent = views.percent;
              return Row(
                spacing: 10,
                children: [
                  NetworkMark(row['platform'] as String, size: 26),
                  Expanded(
                    child: TweenAnimationBuilder(
                      tween: Tween(begin: context.calm ? 1.0 : 0.0, end: 1.0),
                      duration: const Duration(milliseconds: 700),
                      curve: Motion.settle,
                      builder: (_, v, _) => LinearProgressIndicator(
                        value: views.value / top * v,
                        minHeight: 8,
                        color: c.brand,
                        backgroundColor: c.fill,
                        borderRadius: BorderRadius.circular(4),
                      ),
                    ),
                  ),
                  SizedBox(
                    width: 52,
                    child: Text(
                      views.known ? context.compact(views.value) : '–',
                      textAlign: TextAlign.end,
                      style: Ty.subS.on(c.ink),
                    ),
                  ),
                  if (compared)
                    SizedBox(
                      width: 44,
                      child: Text(
                        percent == null ? '' : '${_signed(percent)}%',
                        textAlign: TextAlign.end,
                        style: Ty.capS.on((percent ?? 0) < 0 ? c.bad : c.ok),
                      ),
                    ),
                ],
              );
            }(),
        ],
      ),
    );
  }
}

class _Best extends ConsumerWidget {
  const _Best(this.row);

  final Json row;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final id = row['publication_id'] as String?,
        views = (row['visibility'] as Json)['value'] as int? ?? 0;
    final cover = id == null ? null : ref.watch(postProvider(id)).value?.cover;
    final text = (row['excerpt'] as String? ?? row['title'] as String? ?? '').replaceAll(
      RegExp(r'\s+'),
      ' ',
    );
    return PmCard(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 2),
      child: PmRow(
        lead: cover == null
            ? NetworkMark(row['platform'] as String, size: 44)
            : Cover(cover, size: 56, radius: 14),
        title: context.t.bestPost,
        sub: '${context.t.viewCount(context.number(views))} · $text',
        maxSub: 1,
        onTap: id == null ? null : () => context.push('/post/$id'),
      ),
    );
  }
}
