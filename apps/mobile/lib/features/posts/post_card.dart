import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';

/// The line beside the time: how it went, or how long it still takes.
(String, Color) stateWords(BuildContext context, Post post) {
  final c = context.c, t = context.t;
  return switch (post.state) {
    PostState.live => (t.stateLive, c.ok),
    PostState.partly => (t.statePartly(post.outlets.where((o) => o.isFailed).length), c.bad),
    PostState.failed => (t.stateFailed, c.bad),
    PostState.sending => (post.triesAgain ? t.tryingAgain : t.stateSending, c.brandText),
    PostState.draft => (t.stateDraft, c.ink3),
    PostState.planned when post.reviewState == 'pending' => (t.stateWaiting, c.warn),
    PostState.planned when post.reviewState == 'changes_requested' => (t.stateReturned, c.warn),
    PostState.planned when post.due != null => (t.yourTurn, c.warn),
    PostState.planned => (context.fromNow(post.at!), c.ink3),
  };
}

class PostCard extends StatelessWidget {
  const PostCard(this.post, {super.key, required this.onTap, this.head, this.flies = false});

  final Post post;
  final VoidCallback onTap;

  /// Instead of the time, for lists over many days.
  final String? head;

  /// Its picture flies to the page of the post.
  final bool flies;

  @override
  Widget build(BuildContext context) {
    final c = context.c, cover = post.cover;
    final (words, color) = stateWords(context, post);
    final time = head ?? (post.at == null ? context.t.stateDraft : context.clock(post.at!));
    return Opacity(
      opacity: post.state == PostState.live ? .72 : 1,
      child: PmCard(
        onTap: onTap,
        padding: const EdgeInsets.all(14),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 12,
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 7,
                children: [
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.baseline,
                    textBaseline: TextBaseline.alphabetic,
                    spacing: 8,
                    children: [
                      Text(time, style: Ty.head.on(c.ink)),
                      Expanded(
                        child: Text(
                          words,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: Ty.cap.on(color),
                        ),
                      ),
                    ],
                  ),
                  if (post.text.isNotEmpty)
                    Text(
                      post.text.replaceAll(RegExp(r'\s*\n\s*'), ' '),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Ty.sub.on(c.ink2),
                    ),
                  if (post.outlets.isNotEmpty) NetworkRow(post.platforms),
                ],
              ),
            ),
            if (cover != null)
              flies
                  ? CoverFlight(post.id, child: Cover(cover, size: 82, radius: 16))
                  : Cover(cover, size: 82, radius: 16),
          ],
        ),
      ),
    );
  }
}

/// The picture of a post is one thing: it grows from its card into the page.
class CoverFlight extends StatelessWidget {
  const CoverFlight(this.id, {super.key, required this.child});

  final String id;
  final Widget child;

  @override
  Widget build(BuildContext context) => HeroMode(
    enabled: !context.calm,
    child: Hero(tag: 'cover $id', child: child),
  );
}

/// A square of a picture or a film, with the play sign for films.
class Cover extends StatelessWidget {
  const Cover(this.media, {super.key, required double this.size, this.radius = 13});

  /// As large as the place it stands in.
  const Cover.fill(this.media, {super.key}) : size = null, radius = 0;

  final Media media;
  final double? size;
  final double radius;

  @override
  Widget build(BuildContext context) {
    final play = size == null ? 44.0 : size! * .36;
    return Stack(
      alignment: Alignment.center,
      fit: size == null ? StackFit.expand : StackFit.loose,
      children: [
        Picture(media.thumb, width: size, height: size, radius: radius),
        if (media.isVideo)
          Center(
            widthFactor: size == null ? null : 1,
            heightFactor: size == null ? null : 1,
            child: Container(
              width: play,
              height: play,
              alignment: Alignment.center,
              decoration: const BoxDecoration(shape: BoxShape.circle, color: Color(0x8C120A26)),
              child: PmIcon('play', size: play * .53, color: const Color(0xFFFFFFFF)),
            ),
          ),
      ],
    );
  }
}

/// The point of a post on the trail.
class TrailNode extends StatelessWidget {
  const TrailNode(this.state, {super.key});

  /// Null is a free time.
  final PostState? state;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    Widget disc(Color ground, Widget child) => Container(
      width: 26,
      height: 26,
      alignment: Alignment.center,
      // The plate behind keeps the trail from shining through.
      decoration: BoxDecoration(shape: BoxShape.circle, color: Color.alphaBlend(ground, c.bg)),
      child: child,
    );
    return switch (state) {
      null => Container(
        width: 26,
        height: 26,
        decoration: BoxDecoration(shape: BoxShape.circle, color: c.bg),
        child: CustomPaint(painter: _Ring(c.ink3.withValues(alpha: .5))),
      ),
      PostState.live => disc(c.okSoft, PmIcon('check', size: 15, color: c.ok)),
      PostState.failed ||
      PostState.partly => disc(c.badSoft, PmIcon('triangle-alert', size: 14, color: c.bad)),
      _ => disc(
        c.soft,
        Container(
          width: 9,
          height: 9,
          decoration: BoxDecoration(shape: BoxShape.circle, color: c.brandText),
        ),
      ),
    };
  }
}

class _Ring extends CustomPainter {
  const _Ring(this.color);

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final pen = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5
      ..strokeCap = StrokeCap.round;
    final box = (Offset.zero & size).deflate(.75);
    for (var i = 0; i < 11; i++) {
      canvas.drawArc(box, i * .5712, .22, false, pen);
    }
  }

  @override
  bool shouldRepaint(_Ring old) => old.color != color;
}

/// A free posting time waiting for a post.
class FreeSlot extends StatelessWidget {
  const FreeSlot(this.at, {super.key, required this.onTap});

  final DateTime at;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Press(
      onTap: onTap,
      child: CustomPaint(
        painter: DashedFrame(color: c.ink3.withValues(alpha: .45), radius: Radii.l),
        child: Container(
          height: 52,
          padding: const EdgeInsets.symmetric(horizontal: 14),
          child: Row(
            spacing: 8,
            children: [
              Text(context.clock(at), style: Ty.head.on(c.ink3)),
              Expanded(child: Text(context.t.freeSlot, style: Ty.sub.on(c.ink3))),
              PmIcon('plus', size: 20, color: c.brandText),
            ],
          ),
        ),
      ),
    );
  }
}
