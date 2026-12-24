import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/router.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';

/// The plane flies in along its trail, then the app opens.
class LaunchPage extends ConsumerStatefulWidget {
  const LaunchPage({super.key});

  @override
  ConsumerState<LaunchPage> createState() => _LaunchPageState();
}

class _LaunchPageState extends ConsumerState<LaunchPage> with SingleTickerProviderStateMixin {
  late final _name = AnimationController(vsync: this, duration: const Duration(milliseconds: 600));

  @override
  void initState() {
    super.initState();
    Future.delayed(const Duration(milliseconds: 450), () => mounted ? _name.forward() : null);
  }

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnnotatedRegion(
    value: SystemUiOverlayStyle.light,
    child: DecoratedBox(
      decoration: const BoxDecoration(gradient: Palette.sky),
      child: Stack(
        children: [
          Positioned.fill(
            child: Flight(
              plane: 170,
              path: (s) => Path()
                ..moveTo(s.width * .215, s.height * .655)
                ..cubicTo(
                  s.width * .26,
                  s.height * .54,
                  s.width * .38,
                  s.height * .47,
                  s.width * .57,
                  s.height * .435,
                ),
              onDone: () => ref.read(launchedProvider.notifier).done(),
            ),
          ),
          Align(
            alignment: const Alignment(0, .64),
            child: FadeTransition(
              opacity: _name,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                spacing: 12,
                children: [
                  SvgPicture.asset(
                    'assets/brand/wordmark-white.svg',
                    width: 186,
                    semanticsLabel: 'PostMovo',
                  ),
                  Text(
                    context.t.launchLine,
                    style: Ty.sub.copyWith(
                      color: const Color(0xCCFFFFFF),
                      decoration: TextDecoration.none,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    ),
  );
}
