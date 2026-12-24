import 'dart:math' as math;
import 'dart:ui' show PathMetric;

import 'package:flutter/scheduler.dart' show Ticker;
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/session.dart';
import '../../ui/motion.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';

/// Lies over the app while it starts. It begins as the exact picture of the system's launch
/// screen, the plane in the middle of the purple; the plane turns one loop, the name comes up
/// letter by letter, and the purple opens from the plane onto the page that is ready beneath.
class LaunchCurtain extends ConsumerStatefulWidget {
  const LaunchCurtain({super.key, required this.child});

  final Widget child;

  @override
  ConsumerState<LaunchCurtain> createState() => _LaunchCurtainState();
}

class _LaunchCurtainState extends ConsumerState<LaunchCurtain> with TickerProviderStateMixin {
  late final _intro = AnimationController(vsync: this), _leave = AnimationController(vsync: this);
  Ticker? _ticker;
  bool _begun = false, _ready = false, _leaving = false, _gone = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_begun) return;
    _begun = true;
    if (context.calm) {
      _intro.value = 1;
      Future.delayed(const Duration(milliseconds: 600), _introDone);
    } else {
      // The system fades its launch picture out over the first frames, with the plane in the same
      // place. The loop begins when that is over, or two planes would show for a moment.
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        await Future.delayed(const Duration(milliseconds: 220));
        if (mounted) _play(_intro, 1250, _introDone);
      });
    }
  }

  /// Goes on from picture to picture instead of by the clock: while the app loads, some pictures
  /// take long, and by the clock the plane would jump over most of its loop.
  void _play(AnimationController part, int milliseconds, VoidCallback done) {
    var last = Duration.zero;
    _ticker?.dispose();
    _ticker = createTicker((now) {
      final step = math.min((now - last).inMicroseconds, 22000);
      last = now;
      part.value += step / (milliseconds * 1000);
      if (part.value < 1) return;
      _ticker!.stop();
      done();
    })..start();
  }

  void _introDone() {
    _ready = true;
    _open();
  }

  void _open() {
    if (!mounted || !_ready || _leaving || _gone) return;
    if (ref.read(sessionProvider).state == SessionState.starting) return;
    // One frame for the page beneath, which may have come this moment.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || _leaving || _gone) return;
      _leaving = curtainUp.value = true;
      _play(_leave, 720, () => setState(() => _gone = true));
    });
  }

  @override
  void dispose() {
    _ticker?.dispose();
    _intro.dispose();
    _leave.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    ref.listen(sessionProvider.select((s) => s.state), (_, _) => _open());
    final calm = context.calm;
    return Stack(
      textDirection: TextDirection.ltr,
      fit: StackFit.expand,
      children: [
        AnimatedBuilder(
          animation: _leave,
          builder: (_, child) => Transform.scale(
            scale: _gone || calm ? 1 : 1.07 - .07 * Motion.settle.transform(_leave.value),
            child: child,
          ),
          child: widget.child,
        ),
        if (!_gone)
          AnnotatedRegion(
            value: SystemUiOverlayStyle.light.copyWith(
              statusBarColor: const Color(0x00000000),
              systemNavigationBarColor: const Color(0x00000000),
              systemNavigationBarContrastEnforced: false,
            ),
            child: Semantics(
              label: 'PostMovo',
              child: AbsorbPointer(
                child: AnimatedBuilder(
                  animation: Listenable.merge([_intro, _leave]),
                  builder: (_, _) => calm
                      ? Opacity(opacity: 1 - _leave.value, child: const _Scene(intro: 1, leave: 0))
                      : _Scene(intro: _intro.value, leave: _leave.value),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

double _part(double t, double from, double to, [Curve curve = Curves.linear]) =>
    curve.transform(((t - from) / (to - from)).clamp(0.0, 1.0));

/// Where the plane rests at the end, seen from the middle of the screen.
const _rest = Offset(0, -46);

class _Scene extends StatelessWidget {
  const _Scene({required this.intro, required this.leave});

  final double intro, leave;

  /// The right edge of each letter in the picture of the name, which is 615.6 wide.
  static const _cuts = [0.0, 77.0, 154.5, 217.3, 274.6, 385.5, 465.6, 540.7, 615.6];
  static const _wide = 206.0;

  @override
  Widget build(BuildContext context) {
    final gone = _part(leave, 0, .3, Curves.easeIn);
    return ClipPath(
      clipper: _Hole(_part(leave, .36, 1, const Cubic(.45, 0, .2, 1))),
      child: CustomPaint(
        painter: _SkyPainter(intro, leave),
        child: Align(
          child: Transform.translate(
            offset: Offset(0, 50 + 18 * gone),
            child: Opacity(
              opacity: 1 - gone,
              child: SizedBox(
                width: _wide,
                height: _wide * 101.8 / 615.6 + 8,
                child: Stack(
                  clipBehavior: Clip.none,
                  textDirection: TextDirection.ltr,
                  children: [for (var i = 0; i < 8; i++) _letter(i)],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _letter(int i) {
    final from = .4 + i * .036, t = _part(intro, from, from + .32, Motion.settle);
    return Positioned(
      left: 0,
      top: 26 * (1 - t),
      child: Opacity(
        opacity: _part(intro, from, from + .14),
        child: ClipRect(
          clipper: _Letter(_cuts[i] / 615.6, _cuts[i + 1] / 615.6),
          child: SvgPicture.asset(
            'assets/brand/wordmark-white.svg',
            width: _wide,
            excludeFromSemantics: true,
          ),
        ),
      ),
    );
  }
}

class _Letter extends CustomClipper<Rect> {
  const _Letter(this.from, this.to);

  final double from, to;

  @override
  Rect getClip(Size size) => Rect.fromLTRB(size.width * from, -2, size.width * to, size.height + 2);

  @override
  bool shouldReclip(_Letter old) => false;
}

/// Everything but a round opening, which grows from the plane's place to the far corners.
class _Hole extends CustomClipper<Path> {
  const _Hole(this.open);

  final double open;

  @override
  Path getClip(Size size) {
    final all = Path()..addRect(Offset.zero & size);
    if (open == 0) return all;
    return Path()
      ..fillType = PathFillType.evenOdd
      ..addRect(Offset.zero & size)
      ..addOval(Rect.fromCircle(center: size.center(_rest), radius: _reach(size) * open));
  }

  static double _reach(Size size) =>
      Offset(size.width / 2, size.height / 2 + _rest.dy.abs()).distance + 30;

  @override
  bool shouldReclip(_Hole old) => old.open != open;
}

class _SkyPainter extends CustomPainter {
  const _SkyPainter(this.intro, this.leave);

  final double intro, leave;

  /// How the plane lies in the brand picture: its nose a little up.
  static final _level = math.atan2(-.22, .97);

  static final _loop =
      (Path()
            ..moveTo(0, 0)
            ..cubicTo(58, -13, 104, -44, 104, -98)
            ..cubicTo(104, -150, 70, -184, 24, -184)
            ..cubicTo(-24, -184, -60, -152, -60, -108)
            ..cubicTo(-60, -66, -38, -37.4, _rest.dx, _rest.dy))
          .computeMetrics()
          .first;

  static final _away =
      (Path()
            ..moveTo(_rest.dx, _rest.dy)
            ..cubicTo(110, -72, 210, -190, 300, -470))
          .computeMetrics()
          .first;

  @override
  void paint(Canvas canvas, Size size) {
    final all = Offset.zero & size, middle = size.center(Offset.zero);
    canvas.drawRect(all, Paint()..color = Palette.launch);
    // The evening sky dawns behind the name: light where the plane flies to, deep below. The
    // first frame is as flat as the system's picture.
    final glow = _part(intro, .06, .8, Curves.easeOut);
    if (glow > 0) {
      _light(canvas, all, const Alignment(-.9, 1.05), 1.25, const Color(0xFF31089A), .85 * glow);
      _light(canvas, all, const Alignment(.95, -.8), 1.15, const Color(0xFFB07CFF), .6 * glow);
      _light(canvas, all, const Alignment(0, -.1), .8, const Color(0xFF8A58FF), .45 * glow);
    }
    canvas
      ..save()
      ..translate(middle.dx, middle.dy);

    // It dips a little before it starts, both times.
    final off = _part(leave, .1, .64, const Cubic(.4, 0, .9, .65));
    final PathMetric way;
    final double at, scale, dip;
    if (leave == 0) {
      final t = _part(intro, .08, .84, const Cubic(.45, .05, .25, 1));
      _trail(canvas, _loop, t, _part(intro, .74, .96));
      (way, at) = (_loop, t);
      scale = 1 - .34 * math.sin(math.pi * t);
      dip = math.sin(math.pi * _part(intro, 0, .13)) * (t == 0 ? 1 : 1 - t * 8).clamp(0.0, 1.0);
    } else {
      _trail(canvas, _away, off, 0);
      (way, at) = (_away, off);
      scale = 1 + .35 * off;
      dip = math.sin(math.pi / 2 * _part(leave, 0, .1, Curves.easeOut)) * (1 - off);
    }
    final spot = way.getTangentForOffset(way.length * at)!, ahead = spot.vector;
    canvas
      ..translate(spot.position.dx - ahead.dx * 9 * dip, spot.position.dy - ahead.dy * 9 * dip)
      ..rotate(math.atan2(ahead.dy, ahead.dx) - _level)
      ..scale(120 / 304 * scale)
      ..translate(-289, -258);
    drawPlane(canvas);
    canvas.restore();
  }

  /// A soft light without an edge: its strength falls off like that of a lamp in haze.
  static void _light(Canvas canvas, Rect all, Alignment at, double reach, Color color, double a) =>
      canvas.drawRect(
        all,
        Paint()
          ..shader = RadialGradient(
            colors: [
              for (final k in const [1.0, .74, .41, .15, .03, 0.0]) color.withValues(alpha: a * k),
            ],
          ).createShader(Rect.fromCircle(center: at.withinRect(all), radius: all.width * reach)),
      );

  /// The dashes stand still on the way and grow fainter with their distance to the plane.
  void _trail(Canvas canvas, PathMetric line, double t, double fade) {
    final now = line.length * t - 26, reach = line.length * .55;
    for (var at = 4.0; at < now; at += 21) {
      final near = 1 - (now - at) / reach;
      if (near <= 0) continue;
      canvas.drawPath(
        line.extractPath(at, math.min(at + 9.5, now)),
        Paint()
          ..color = Palette.skyTrail.withValues(alpha: near * (1 - fade))
          ..style = PaintingStyle.stroke
          ..strokeWidth = 5
          ..strokeCap = StrokeCap.round,
      );
    }
  }

  @override
  bool shouldRepaint(_SkyPainter old) => old.intro != intro || old.leave != leave;
}
