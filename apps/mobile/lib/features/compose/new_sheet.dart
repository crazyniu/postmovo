import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';

import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../ideas/kept_idea.dart';
import '../posts/posts_data.dart';
import 'compose_page.dart';
import 'kept.dart';

/// What the New button offers. Pictures come through the system's own picker, so the app never
/// asks to see the whole photo library.
void showNew(BuildContext context) {
  HapticFeedback.lightImpact();
  showSheet<void>(context, (_) => const _NewSheet());
}

class _NewSheet extends ConsumerWidget {
  const _NewSheet();

  void _go(BuildContext context, String path, [Object? extra]) {
    final router = GoRouter.of(context);
    Navigator.of(context).pop();
    router.push(path, extra: extra);
  }

  Future<void> _pick(BuildContext context, Future<List<XFile>> Function(ImagePicker) from) async {
    final sorry = context.t.photosClosed;
    try {
      final files = await from(ImagePicker());
      if (files.isNotEmpty && context.mounted) _go(context, '/compose', ComposeStart(files: files));
    } on PlatformException {
      if (context.mounted) say(context, sorry, bad: true);
    }
  }

  Future<void> _speak(BuildContext context, WidgetRef ref) async {
    final under = Navigator.of(context, rootNavigator: true);
    final box = ProviderScope.containerOf(context);
    Navigator.of(context).pop();
    await speakIdea(under.context, box);
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, drafts = ref.watch(draftsProvider).value;
    final kept = ref.watch(keptHereProvider).where((k) => !k.isIdea).toList(),
        there = {for (final k in kept) ?k.id};
    Widget big(
      String icon,
      String title,
      String sub,
      Color ground,
      Color ink,
      VoidCallback onTap,
    ) => Expanded(
      child: Press(
        onTap: onTap,
        child: Container(
          height: 128,
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(color: ground, borderRadius: BorderRadius.circular(Radii.xl)),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Rise.pop(order: 3, child: PmIcon(icon, size: 26, color: ink)),
              const Spacer(),
              FittedBox(
                fit: BoxFit.scaleDown,
                child: Text(title, style: Ty.head.on(ink)),
              ),
              FittedBox(
                fit: BoxFit.scaleDown,
                child: Text(sub, style: Ty.sub.on(ink)),
              ),
            ],
          ),
        ),
      ),
    );
    Widget from(String icon, String title, VoidCallback onTap) => Expanded(
      child: Press(
        onTap: onTap,
        child: Container(
          height: 84,
          decoration: BoxDecoration(color: c.fill, borderRadius: BorderRadius.circular(Radii.l)),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            spacing: 7,
            children: [
              Rise.pop(order: 5, child: PmIcon(icon, size: 24, color: c.ink)),
              Text(title, style: Ty.subS.on(c.ink2)),
            ],
          ),
        ),
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: risen([
        Row(
          spacing: 12,
          children: [
            big(
              'pencil',
              t.writePost,
              t.forNowOrLater,
              c.brand,
              Palette.onBrand,
              () => _go(context, '/compose'),
            ),
            big(
              'lightbulb',
              t.saveIdea,
              t.justForYou,
              c.soft,
              c.brandText,
              () => _go(context, '/ideas/new'),
            ),
          ],
        ),
        const SizedBox(height: 18),
        Text(t.startFrom, style: Ty.subS.on(c.ink2)),
        const SizedBox(height: 10),
        Row(
          spacing: 10,
          children: [
            from('image', t.fromPhotos, () => _pick(context, (p) => p.pickMultipleMedia())),
            from('camera', t.fromCamera, () {
              _pick(context, (p) async => [?await p.pickImage(source: ImageSource.camera)]);
            }),
            from('play', t.fromFilm, () {
              _pick(context, (p) async => [?await p.pickVideo(source: ImageSource.camera)]);
            }),
          ],
        ),
        const SizedBox(height: 8),
        PmRow(icon: 'mic', title: t.speakIt, sub: t.speakItSub, onTap: () => _speak(context, ref)),
        PmRow(
          icon: 'clock',
          title: t.drafts,
          sub: drafts == null && kept.isEmpty
              ? ''
              : t.unfinished(
                  kept.length + (drafts ?? const []).where((p) => !there.contains(p.id)).length,
                ),
          onTap: () => _go(context, '/drafts'),
        ),
      ]),
    );
  }
}
