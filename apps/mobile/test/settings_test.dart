import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/core/settings.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('English until somebody chooses, also a choice to follow the phone is kept', () async {
    SharedPreferences.setMockInitialValues({});
    expect((await Settings.load()).language, const Locale('en'));
    final box = ProviderContainer();
    addTearDown(box.dispose);
    await box.read(settingsProvider.notifier).setLanguage(const Locale('zh'));
    expect((await Settings.load()).language, const Locale('zh'));
    await box.read(settingsProvider.notifier).setLanguage(null);
    expect((await Settings.load()).language, isNull);
  });
}
