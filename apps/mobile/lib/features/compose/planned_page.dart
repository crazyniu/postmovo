import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';

/// The plane leaves the picture along its trail: the post is planned, and when is said clearly.
class PlannedPage extends ConsumerStatefulWidget {
  const PlannedPage({super.key, required this.post, required this.at});

  final Post post;
  final DateTime at;

  @override
  ConsumerState<PlannedPage> createState() => _PlannedPageState();
}

class _PlannedPageState extends ConsumerState<PlannedPage> with SingleTickerProviderStateMixin {
  late final _words = AnimationController(vsync: this, duration: const Duration(milliseconds: 500));

  @override
  void initState() {
    super.initState();
    HapticFeedback.lightImpact();
    Future.delayed(const Duration(milliseconds: 350), () => mounted ? _words.forward() : null);
  }

  @override
  void dispose() {
    _words.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, post = widget.post;
    const white = Color(0xFFFFFFFF);
    return AnnotatedRegion(
      value: SystemUiOverlayStyle.light,
      child: Scaffold(
        body: DecoratedBox(
          decoration: const BoxDecoration(gradient: Palette.sky),
          child: SafeArea(
            minimum: const EdgeInsets.only(bottom: 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Expanded(
                  child: Stack(
                    children: [
                      Positioned.fill(
                        child: Flight(
                          plane: 112,
                          duration: const Duration(milliseconds: 1300),
                          path: (s) => Path()
                            ..moveTo(66, s.height - 110)
                            ..cubicTo(
                              s.width * .24,
                              s.height * .56,
                              s.width * .44,
                              s.height * .42,
                              s.width * .74,
                              s.height * .35,
                            ),
                          onDone: HapticFeedback.heavyImpact,
                        ),
                      ),
                      Positioned(
                        left: 24,
                        bottom: 24,
                        child: post.cover != null
                            ? Cover(post.cover!, size: 92, radius: 22)
                            : Container(
                                width: 92,
                                height: 92,
                                padding: const EdgeInsets.all(12),
                                decoration: BoxDecoration(
                                  color: white,
                                  borderRadius: BorderRadius.circular(22),
                                ),
                                child: Text(
                                  post.text,
                                  maxLines: 4,
                                  overflow: TextOverflow.ellipsis,
                                  style: Ty.capS.on(const Color(0xFF3B0F8F)),
                                ),
                              ),
                      ),
                    ],
                  ),
                ),
                FadeTransition(
                  opacity: _words,
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 20),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        FittedBox(
                          fit: BoxFit.scaleDown,
                          child: Text(
                            t.plannedFor(context.clock(widget.at)),
                            style: Ty.big.on(white),
                          ),
                        ),
                        const SizedBox(height: 6),
                        Text(
                          t.plannedText(post.outlets.length, context.dayWord(widget.at)),
                          style: Ty.body.on(white.withValues(alpha: .8)),
                        ),
                        const SizedBox(height: 16),
                        NetworkRow(post.platforms, size: 34),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 40),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 20),
                  child: Column(
                    children: [
                      BigButton(t.done, kind: Kind.white, onTap: () => context.pop()),
                      const SizedBox(height: 4),
                      TextAction(
                        t.writeAnother,
                        style: Ty.bodyS,
                        color: white,
                        onTap: () => context.pushReplacement('/compose'),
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
  }
}
