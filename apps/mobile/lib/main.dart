import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import 'core/router.dart';
import 'core/settings.dart';
import 'core/upkeep.dart';
import 'features/plans/store.dart';
import 'features/start/launch_curtain.dart';
import 'l10n/strings.dart';
import 'ui/tokens.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  SystemChrome.setEnabledSystemUIMode(SystemUiMode.edgeToEdge);
  final settings = await Settings.load();
  runApp(
    ProviderScope(
      overrides: [settingsProvider.overrideWith(() => SettingsNotifier(settings))],
      child: const PostMovo(),
    ),
  );
}

class PostMovo extends ConsumerWidget {
  const PostMovo({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    ref.watch(cashierProvider);
    ref.watch(upkeepProvider);
    return MaterialApp.router(
      title: 'PostMovo',
      debugShowCheckedModeBanner: false,
      theme: themeOf(Palette.light),
      darkTheme: themeOf(Palette.night),
      themeAnimationDuration: const Duration(milliseconds: 360),
      themeMode: ref.watch(settingsProvider.select((s) => s.look)),
      locale: ref.watch(settingsProvider.select((s) => s.language)),
      supportedLocales: Strings.supportedLocales,
      localizationsDelegates: Strings.localizationsDelegates,
      routerConfig: ref.watch(routerProvider),
      builder: (context, child) => AnnotatedRegion(
        value: (context.c.dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark).copyWith(
          statusBarColor: const Color(0x00000000),
          systemNavigationBarColor: const Color(0x00000000),
          systemNavigationBarContrastEnforced: false,
        ),
        // Beyond 1.4 the calendar's cells no longer hold their numbers.
        child: MediaQuery.withClampedTextScaling(
          maxScaleFactor: 1.4,
          child: LaunchCurtain(child: child!),
        ),
      ),
    );
  }
}
