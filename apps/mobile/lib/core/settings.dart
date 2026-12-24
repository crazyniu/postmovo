import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// What belongs to this phone only: the look and the language.
class Settings {
  const Settings({this.look = ThemeMode.system, this.language});

  final ThemeMode look;

  /// Null follows the phone.
  final Locale? language;
}

class SettingsNotifier extends Notifier<Settings> {
  @override
  Settings build() {
    SharedPreferences.getInstance().then((saved) {
      final language = saved.getString('language');
      state = Settings(
        look: ThemeMode.values.asNameMap()[saved.getString('look')] ?? ThemeMode.system,
        language: language == null ? null : Locale(language),
      );
    });
    return const Settings();
  }

  Future<void> setLook(ThemeMode look) async {
    state = Settings(look: look, language: state.language);
    (await SharedPreferences.getInstance()).setString('look', look.name);
  }

  Future<void> setLanguage(Locale? language) async {
    state = Settings(look: state.look, language: language);
    final saved = await SharedPreferences.getInstance();
    language == null
        ? saved.remove('language')
        : saved.setString('language', language.languageCode);
  }
}

final settingsProvider = NotifierProvider<SettingsNotifier, Settings>(SettingsNotifier.new);
