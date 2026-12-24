import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'plane.dart';
import 'tokens.dart';

/// Pull a page down to look again: the plane comes down with the finger, circles its dashed
/// ring while the answer is on its way, and flies off when it is there.
class PullToRefresh extends StatefulWidget {
  const PullToRefresh({super.key, required this.onRefresh, required this.child});

  final Future<void> Function() onRefresh;
  final Widget child;

  @override
  State<PullToRefresh> createState() => _PullToRefreshState();
}

class _PullToRefreshState extends State<PullToRefresh> with TickerProviderStateMixin {
  static const _size = 42.0, _rest = 14.0;

  late final _turn = AnimationController(vsync: this, duration: const Duration(milliseconds: 1100));

  /// 0 hidden above the edge, 1 in its place, 2 flown off.
  late final _place = AnimationController(
    vsync: this,
    upperBound: 2,
    duration: const Duration(milliseconds: 260),
  );
  RefreshIndicatorStatus? _state;

  bool get _held => _state == RefreshIndicatorStatus.drag || _state == RefreshIndicatorStatus.armed;

  void _status(RefreshIndicatorStatus? state) {
    if (!mounted) return;
    setState(() => _state = state);
    switch (state) {
      case RefreshIndicatorStatus.armed:
        HapticFeedback.lightImpact();
      case RefreshIndicatorStatus.snap || RefreshIndicatorStatus.refresh:
        _place.animateTo(1, curve: Motion.settle);
        if (!context.calm && !_turn.isAnimating) _turn.repeat();
      case RefreshIndicatorStatus.done:
        _place.animateTo(2, curve: Curves.easeIn).whenComplete(_rested);
      case RefreshIndicatorStatus.canceled:
        _place.animateTo(0, curve: Curves.easeOut).whenComplete(_rested);
      default:
        break;
    }
  }

  void _rested() {
    if (!mounted) return;
    _turn.stop();
    _place.value = 0;
  }

  bool _pull(ScrollNotification note) {
    if (note.depth == 0 && _held && note.metrics.axis == Axis.vertical) {
      // The bouncing list tells how far it was pulled by a place before its beginning.
      _place.value = ((note.metrics.minScrollExtent - note.metrics.pixels) / 74).clamp(0, 1);
    }
    return false;
  }

  @override
  void dispose() {
    _turn.dispose();
    _place.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Stack(
    fit: StackFit.expand,
    children: [
      NotificationListener<ScrollNotification>(
        onNotification: _pull,
        child: RefreshIndicator.noSpinner(
          onRefresh: widget.onRefresh,
          onStatusChange: _status,
          child: widget.child,
        ),
      ),
      Positioned(
        left: 0,
        right: 0,
        top: 0,
        child: IgnorePointer(
          child: AnimatedBuilder(
            animation: Listenable.merge([_place, _turn]),
            builder: (context, _) {
              final at = _place.value;
              if (at == 0) return const SizedBox.shrink();
              final off = (at - 1).clamp(0.0, 1.0), on = at.clamp(0.0, 1.0);
              return Center(
                child: Opacity(
                  opacity: (on * 1.6).clamp(0.0, 1.0) * (1 - off),
                  child: Transform.translate(
                    offset: Offset(150 * off, _rest * on - (1 - on) * _size - 90 * off),
                    child: Transform.scale(
                      scale: .6 + .4 * on,
                      child: Transform.rotate(
                        // The nose follows the finger until it lies level.
                        angle: off > 0 ? -.35 * off : (1 - on) * 1.1,
                        child: _disc(context),
                      ),
                    ),
                  ),
                ),
              );
            },
          ),
        ),
      ),
    ],
  );

  Widget _disc(BuildContext context) => SizedBox.square(
    dimension: _size + 14,
    child: Stack(
      alignment: Alignment.center,
      children: [
        if (_turn.isAnimating)
          Transform.rotate(
            angle: _turn.value * 2 * math.pi,
            child: CustomPaint(
              size: const Size.square(_size + 12),
              painter: TrailPainter(
                (s) => Path()..addArc((Offset.zero & s).deflate(2), 0, 4.2),
                color: context.c.trail,
                dash: 4,
                gap: 7,
              ),
            ),
          ),
        DecoratedBox(
          decoration: BoxDecoration(shape: BoxShape.circle, boxShadow: Shadows.float),
          child: AnimatedScale(
            scale: _state == RefreshIndicatorStatus.armed ? 1.1 : 1,
            duration: const Duration(milliseconds: 200),
            curve: Motion.spring,
            child: const PlaneDisc(size: _size),
          ),
        ),
      ],
    ),
  );
}
