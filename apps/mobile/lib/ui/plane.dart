import 'dart:math' as math;
import 'dart:ui' show PathMetric;

import 'package:material_ui/material_ui.dart';

import 'tokens.dart';

final _wing = Path()
  ..moveTo(149, 156)
  ..lineTo(453, 226)
  ..lineTo(217, 260)
  ..close();
final _fold = Path()
  ..moveTo(217, 260)
  ..lineTo(453, 226)
  ..lineTo(168, 375)
  ..close();

/// Draws the plane in the measures of the brand picture: 304 wide, its middle at (289, 258).
void drawPlane(Canvas canvas) => canvas
  ..drawPath(_wing, Paint()..color = const Color(0xFFFFFFFF))
  ..drawPath(_fold, Paint()..color = const Color(0xFFD6C6FF));

/// The paper plane of the brand, pointing to the right and slightly up.
class Plane extends StatelessWidget {
  const Plane({super.key, this.size = 48});

  final double size;

  @override
  Widget build(BuildContext context) =>
      CustomPaint(size: Size.square(size), painter: const _PlanePainter());
}

class _PlanePainter extends CustomPainter {
  const _PlanePainter();

  @override
  void paint(Canvas canvas, Size size) {
    final k = size.width / 48 * .1284, shift = -14.5 / .1284;
    canvas
      ..save()
      ..scale(k)
      ..translate(shift, shift);
    drawPlane(canvas);
    canvas.restore();
  }

  @override
  bool shouldRepaint(_PlanePainter old) => false;
}

/// The plane on its purple disc.
class PlaneDisc extends StatelessWidget {
  const PlaneDisc({super.key, this.size = 104});

  final double size;

  @override
  Widget build(BuildContext context) => Container(
    width: size,
    height: size,
    alignment: Alignment.center,
    decoration: BoxDecoration(shape: BoxShape.circle, color: context.c.brand),
    child: Plane(size: size * .92),
  );
}

/// The dashed trail the plane leaves behind. [progress] shows it from its start.
class TrailPainter extends CustomPainter {
  const TrailPainter(
    this.path, {
    required this.color,
    this.width = 2.5,
    this.dash = 5,
    this.gap = 8,
    this.progress = 1,
  });

  final Path Function(Size size) path;
  final Color color;
  final double width, dash, gap, progress;

  @override
  void paint(Canvas canvas, Size size) {
    final pen = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..strokeCap = StrokeCap.round;
    for (final PathMetric line in path(size).computeMetrics()) {
      final end = line.length * progress;
      for (var at = 0.0; at < end; at += dash + gap) {
        canvas.drawPath(line.extractPath(at, math.min(at + dash, end)), pen);
      }
    }
  }

  @override
  bool shouldRepaint(TrailPainter old) =>
      old.progress != progress || old.color != color || old.width != width;
}

/// A dashed rounded frame: a free place that waits for a post.
class DashedFrame extends CustomPainter {
  const DashedFrame({required this.color, required this.radius, this.dash = 5, this.gap = 5});

  final Color color;
  final double radius, dash, gap;

  @override
  void paint(Canvas canvas, Size size) => TrailPainter(
    (s) => Path()
      ..addRRect(RRect.fromRectAndRadius((Offset.zero & s).deflate(.75), Radius.circular(radius))),
    color: color,
    width: 1.5,
    dash: dash,
    gap: gap,
  ).paint(canvas, size);

  @override
  bool shouldRepaint(DashedFrame old) => old.color != color;
}

/// Flies the plane along [path] and draws the trail behind it. Without motion the
/// plane stands at the end of its trail.
class Flight extends StatefulWidget {
  const Flight({
    super.key,
    required this.path,
    required this.plane,
    this.duration = const Duration(milliseconds: 1400),
    this.color = Palette.skyTrail,
    this.width = 5,
    this.dash = 9,
    this.gap = 12,
    this.onDone,
    this.disc = false,
  });

  final Path Function(Size size) path;
  final double plane, width, dash, gap;
  final Duration duration;
  final Color color;
  final VoidCallback? onDone;
  final bool disc;

  @override
  State<Flight> createState() => _FlightState();
}

class _FlightState extends State<Flight> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(vsync: this, duration: widget.duration);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_clock.isAnimating || _clock.isCompleted) return;
    if (context.calm) {
      _clock.value = 1;
      Future.delayed(
        const Duration(milliseconds: 600),
        () => mounted ? widget.onDone?.call() : null,
      );
    } else {
      _clock.forward().whenComplete(() => mounted ? widget.onDone?.call() : null);
    }
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, box) => AnimatedBuilder(
      animation: _clock,
      builder: (context, _) {
        final t = Motion.settle.transform(_clock.value);
        // A page still being laid out can have no size yet, and then no line either.
        final line = widget.path(box.biggest).computeMetrics().firstOrNull;
        if (line == null) return const SizedBox.expand();
        final spot = line.getTangentForOffset(line.length * t)!;
        final last = line.getTangentForOffset(line.length)!;
        return Stack(
          clipBehavior: Clip.none,
          children: [
            Positioned.fill(
              child: CustomPaint(
                painter: TrailPainter(
                  widget.path,
                  color: widget.color,
                  width: widget.width,
                  dash: widget.dash,
                  gap: widget.gap,
                  progress: t,
                ),
              ),
            ),
            Positioned(
              left: spot.position.dx - widget.plane * .3,
              top: spot.position.dy - widget.plane * .72,
              // It leans into the curve and lies level at the end.
              child: Transform.rotate(
                angle: widget.disc ? 0 : (last.angle - spot.angle) * .55,
                child: widget.disc ? PlaneDisc(size: widget.plane) : Plane(size: widget.plane),
              ),
            ),
          ],
        );
      },
    ),
  );
}
