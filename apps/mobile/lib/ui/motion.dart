import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/scheduler.dart';
import 'package:material_ui/material_ui.dart';

import 'parts.dart';
import 'tokens.dart';

/// False while the launch curtain hides the first page. Entrances wait for it.
final curtainUp = ValueNotifier(false);

/// What comes up in here belongs together: the parts follow each other when the content
/// appears, and parts that a list builds later while scrolling simply stand there.
/// A new [key] makes the content appear anew.
class Stage extends StatefulWidget {
  const Stage({super.key, this.show, required this.child});

  /// What is on. When it changes, parts that are new enter one after the other again.
  final Object? show;
  final Widget child;

  @override
  State<Stage> createState() => StageState();
}

class StageState extends State<Stage> {
  Duration? _from;

  /// The entrances are over a little after the curtain went up, or the content came.
  bool get late {
    if (!curtainUp.value) return false;
    final now = SchedulerBinding.instance.currentSystemFrameTimeStamp;
    return now - (_from ??= now) > const Duration(milliseconds: 260);
  }

  @override
  void didUpdateWidget(Stage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.show != widget.show) again();
  }

  /// What was loading has come: its parts may enter one after the other again.
  void again() => _from = null;

  @override
  Widget build(BuildContext context) => _StageScope(this, child: widget.child);
}

class _StageScope extends InheritedWidget {
  const _StageScope(this.stage, {required super.child});

  final StageState stage;

  @override
  bool updateShouldNotify(_StageScope old) => false;
}

/// Comes up a little and fades in when it first shows, the [order]th of its page.
class Rise extends StatefulWidget {
  const Rise({
    super.key,
    this.order = 0,
    this.dy = 16,
    this.from = 1,
    this.curve = Motion.settle,
    this.always = false,
    required this.child,
  });

  /// Pops up from a smaller size with a light spring: marks, nodes, badges.
  const Rise.pop({super.key, this.order = 0, this.always = false, required this.child})
    : dy = 0,
      from = .5,
      curve = Motion.spring;

  final int order;
  final double dy, from;
  final Curve curve;

  /// Also when it comes later than its page: something the person just added.
  final bool always;
  final Widget child;

  @override
  State<Rise> createState() => _RiseState();
}

class _RiseState extends State<Rise> with SingleTickerProviderStateMixin {
  static final _fade = CurveTween(curve: const Interval(0, .6, curve: Curves.easeOut));
  late final _clock = AnimationController(vsync: this, duration: const Duration(milliseconds: 460));
  Timer? _wait;
  bool _set = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_set) return;
    _set = true;
    final stage = context.getInheritedWidgetOfExactType<_StageScope>()?.stage;
    if (context.calm || !widget.always && (stage?.late ?? false)) {
      _clock.value = 1;
    } else {
      _start();
    }
  }

  @override
  void didUpdateWidget(Rise old) {
    super.didUpdateWidget(old);
    // What takes the place of the grey plates appears; it does not jump in.
    if (old.child is Skeleton && widget.child is! Skeleton && !context.calm) {
      context.getInheritedWidgetOfExactType<_StageScope>()?.stage.again();
      _clock.value = 0;
      _start();
    }
  }

  void _start() {
    if (!curtainUp.value) {
      curtainUp.addListener(_up);
      return;
    }
    final order = widget.order.clamp(0, 9);
    if (order == 0) {
      _clock.forward();
    } else {
      _wait?.cancel();
      _wait = Timer(Duration(milliseconds: 45 * order), () => mounted ? _clock.forward() : null);
    }
  }

  void _up() {
    curtainUp.removeListener(_up);
    if (mounted) _start();
  }

  @override
  void dispose() {
    curtainUp.removeListener(_up);
    _wait?.cancel();
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => FadeTransition(
    opacity: _clock.drive(_fade),
    child: AnimatedBuilder(
      animation: _clock,
      builder: (_, child) {
        final t = widget.curve.transform(_clock.value);
        return Transform.translate(
          offset: Offset(0, widget.dy * (1 - t)),
          child: widget.from == 1
              ? child
              : Transform.scale(scale: widget.from + (1 - widget.from) * t, child: child),
        );
      },
      child: widget.child,
    ),
  );
}

/// The children of a column, one after the other. Those that fill free space stay as they are.
List<Widget> risen(List<Widget> children, {int from = 0}) {
  var order = from;
  return [
    for (final child in children)
      if (child is Flexible || child is Spacer || child is Positioned || child is Skeleton)
        child
      else if (child is SizedBox && child.child == null)
        child
      else
        Rise(key: child.key, order: order++, child: child),
  ];
}

/// Runs from 0 to 1 once when it first shows: a trail that is drawn, a bar that grows.
/// A new [key] runs it again.
class Once extends StatefulWidget {
  const Once({
    super.key,
    this.duration = const Duration(milliseconds: 800),
    this.after = Duration.zero,
    this.curve = Motion.settle,
    required this.builder,
  });

  final Duration duration, after;
  final Curve curve;
  final Widget Function(BuildContext context, double t) builder;

  @override
  State<Once> createState() => _OnceState();
}

class _OnceState extends State<Once> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(vsync: this, duration: widget.duration);
  Timer? _wait;
  bool _set = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_set) return;
    _set = true;
    if (context.calm) {
      _clock.value = 1;
    } else if (curtainUp.value) {
      _start();
    } else {
      curtainUp.addListener(_start);
    }
  }

  void _start() {
    curtainUp.removeListener(_start);
    if (!mounted) return;
    _wait = Timer(widget.after, () => mounted ? _clock.forward() : null);
  }

  @override
  void dispose() {
    curtainUp.removeListener(_start);
    _wait?.cancel();
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: _clock,
    builder: (context, _) => widget.builder(context, widget.curve.transform(_clock.value)),
  );
}

/// A number that counts up to its value, and on to the next one.
class CountUp extends StatelessWidget {
  const CountUp(this.value, {super.key, required this.builder});

  final double value;
  final Widget Function(BuildContext context, double now) builder;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder(
    tween: Tween(begin: 0.0, end: value),
    duration: context.calm ? Duration.zero : const Duration(milliseconds: 900),
    curve: Motion.settle,
    builder: (context, now, _) => builder(context, now),
  );
}

/// A line of text that gives way to the next: the old one leaves upwards, the new one follows.
class Words extends StatelessWidget {
  const Words(
    this.text, {
    super.key,
    required this.child,
    this.align = AlignmentDirectional.centerStart,
  });

  /// Tells one line from the next.
  final Object text;
  final AlignmentGeometry align;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final calm = context.calm;
    return AnimatedSwitcher(
      duration: calm ? Duration.zero : const Duration(milliseconds: 280),
      reverseDuration: calm ? Duration.zero : const Duration(milliseconds: 120),
      layoutBuilder: (now, before) => Stack(alignment: align, children: [...before, ?now]),
      transitionBuilder: (child, show) {
        final comes = child.key == ValueKey(text), way = comes ? .28 : -.28;
        return FadeTransition(
          opacity: show,
          child: SlideTransition(
            position: show.drive(
              Tween(
                begin: Offset(0, way),
                end: Offset.zero,
              ).chain(CurveTween(curve: Motion.settle)),
            ),
            child: child,
          ),
        );
      },
      child: KeyedSubtree(key: ValueKey(text), child: child),
    );
  }
}

/// Makes room for its child, and closes the gap when there is none.
class Reveal extends StatelessWidget {
  const Reveal({super.key, this.aside = false, required this.child});

  /// Null when there is nothing to show.
  final Widget? child;

  /// It leaves to the side, as something that is dealt with.
  final bool aside;

  @override
  Widget build(BuildContext context) {
    final calm = context.calm;
    return AnimatedSize(
      duration: calm ? const Duration(milliseconds: 1) : const Duration(milliseconds: 320),
      curve: Motion.glide,
      alignment: Alignment.topCenter,
      child: AnimatedSwitcher(
        duration: calm ? Duration.zero : const Duration(milliseconds: 260),
        layoutBuilder: (now, before) => Stack(
          children: [
            for (final old in before) Positioned(left: 0, right: 0, top: 0, child: old),
            ?now,
          ],
        ),
        transitionBuilder: (child, show) => FadeTransition(
          opacity: show,
          child: aside
              ? SlideTransition(
                  textDirection: Directionality.of(context),
                  position: show.drive(
                    Tween(
                      begin: const Offset(.35, 0),
                      end: Offset.zero,
                    ).chain(CurveTween(curve: Motion.settle)),
                  ),
                  child: child,
                )
              : child,
        ),
        child: child == null
            ? const SizedBox(width: double.infinity)
            : KeyedSubtree(key: ValueKey(child.runtimeType), child: child!),
      ),
    );
  }
}

/// One page of a strip gives way to the next, from the side the person went to.
class Turn extends StatefulWidget {
  const Turn({super.key, required this.page, this.by = 24, required this.child});

  /// Tells the pages apart and in which order they lie.
  final int page;
  final double by;
  final Widget child;

  @override
  State<Turn> createState() => _TurnState();
}

class _TurnState extends State<Turn> {
  int _way = 0;

  @override
  void didUpdateWidget(Turn old) {
    super.didUpdateWidget(old);
    if (old.page != widget.page) _way = widget.page > old.page ? 1 : -1;
  }

  @override
  Widget build(BuildContext context) {
    final calm = context.calm, key = ValueKey(widget.page);
    final way = Directionality.of(context) == TextDirection.rtl ? -_way : _way;
    return AnimatedSwitcher(
      duration: calm ? Duration.zero : const Duration(milliseconds: 340),
      reverseDuration: calm ? Duration.zero : const Duration(milliseconds: 130),
      layoutBuilder: (now, before) => Stack(
        clipBehavior: Clip.none,
        children: [
          for (final old in before) Positioned(left: 0, right: 0, top: 0, child: old),
          ?now,
        ],
      ),
      transitionBuilder: (child, show) => FadeTransition(
        opacity: show,
        child: AnimatedBuilder(
          animation: show,
          builder: (_, child) => Transform.translate(
            offset: Offset(
              (child!.key == key ? way : -way) *
                  widget.by *
                  (1 - Motion.settle.transform(show.value)),
              0,
            ),
            child: child,
          ),
          child: child,
        ),
      ),
      child: KeyedSubtree(key: key, child: widget.child),
    );
  }
}

/// Swells once when [value] changes: a count, a price, a mark.
class Pop extends StatefulWidget {
  const Pop({super.key, required this.value, required this.child, this.size = 1.14});

  final Object? value;
  final double size;
  final Widget child;

  @override
  State<Pop> createState() => _PopState();
}

class _PopState extends State<Pop> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(vsync: this, duration: const Duration(milliseconds: 380));
  static final _bump = TweenSequence([
    TweenSequenceItem(
      tween: Tween(begin: 0.0, end: 1.0).chain(CurveTween(curve: Curves.easeOut)),
      weight: 35,
    ),
    TweenSequenceItem(
      tween: Tween(begin: 1.0, end: 0.0).chain(CurveTween(curve: Motion.spring)),
      weight: 65,
    ),
  ]);

  @override
  void didUpdateWidget(Pop old) {
    super.didUpdateWidget(old);
    if (old.value != widget.value && !context.calm) _clock.forward(from: 0);
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: _clock,
    builder: (_, child) =>
        Transform.scale(scale: 1 + (widget.size - 1) * _bump.transform(_clock.value), child: child),
    child: widget.child,
  );
}

/// Shakes its head when [wrong] appears: what was typed is not right.
class Shake extends StatefulWidget {
  const Shake({super.key, required this.wrong, required this.child});

  final bool wrong;
  final Widget child;

  @override
  State<Shake> createState() => _ShakeState();
}

class _ShakeState extends State<Shake> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(vsync: this, duration: const Duration(milliseconds: 420));

  @override
  void didUpdateWidget(Shake old) {
    super.didUpdateWidget(old);
    if (widget.wrong && !old.wrong && !context.calm) _clock.forward(from: 0);
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: _clock,
    builder: (_, child) {
      final t = _clock.value;
      return Transform.translate(
        offset: Offset(math.sin(t * math.pi * 6) * 9 * (1 - t), 0),
        child: child,
      );
    },
    child: widget.child,
  );
}

/// One thing takes the place of another in the same spot: a word and the turning ring, two icons.
class Swap extends StatelessWidget {
  const Swap({super.key, required this.child, this.from = .8});

  final double from;

  /// Needs its own key for each state.
  final Widget child;

  @override
  Widget build(BuildContext context) => AnimatedSwitcher(
    duration: context.calm ? Duration.zero : const Duration(milliseconds: 220),
    switchInCurve: Motion.settle,
    switchOutCurve: Curves.easeIn,
    transitionBuilder: (child, show) => FadeTransition(
      opacity: show,
      child: ScaleTransition(
        scale: Tween(begin: from, end: 1.0).animate(show),
        child: child,
      ),
    ),
    child: child,
  );
}

/// A ring spreads from its child again and again: this is going on right now.
class Ripple extends StatefulWidget {
  const Ripple({super.key, required this.color, required this.child});

  final Color color;
  final Widget child;

  @override
  State<Ripple> createState() => _RippleState();
}

class _RippleState extends State<Ripple> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1500),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (context.calm) {
      _clock.stop();
    } else if (!_clock.isAnimating) {
      _clock.repeat();
    }
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) =>
      CustomPaint(painter: _Ring(_clock, widget.color), child: widget.child);
}

class _Ring extends CustomPainter {
  _Ring(this.clock, this.color) : super(repaint: clock);

  final Animation<double> clock;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    if (clock.value == 0) return;
    final t = Curves.easeOut.transform(clock.value);
    canvas.drawCircle(
      size.center(Offset.zero),
      size.shortestSide / 2 * (1 + 1.6 * t),
      Paint()..color = color.withValues(alpha: .35 * (1 - t)),
    );
  }

  @override
  bool shouldRepaint(_Ring old) => old.color != color;
}

/// Floats a few pixels up and down, each in its own time.
class Bob extends StatefulWidget {
  const Bob({super.key, this.order = 0, this.by = 5, required this.child});

  final int order;
  final double by;
  final Widget child;

  @override
  State<Bob> createState() => _BobState();
}

class _BobState extends State<Bob> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(
    vsync: this,
    duration: Duration(milliseconds: 3400 + widget.order * 260),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (context.calm) {
      _clock.stop();
    } else if (!_clock.isAnimating) {
      _clock.repeat();
    }
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: _clock,
    builder: (_, child) => Transform.translate(
      offset: Offset(0, widget.by * math.sin((_clock.value + widget.order / 6) * 2 * math.pi)),
      child: child,
    ),
    child: widget.child,
  );
}
