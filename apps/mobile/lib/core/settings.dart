import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// What belongs to this phone only: the look and the language.
class Settings {
  const Settings({this.look = ThemeMode.system, this.language = const Locale('en')});

  final ThemeMode look;

  /// English until somebody chooses; null follows the phone.
  final Locale? language;

  /// Read before the first page, so that no page starts in another language or look.
  static Future<Settings> load() async {
    final saved = await SharedPreferences.getInstance();
    return Settings(
      look: ThemeMode.values.asNameMap()[saved.getString(_look)] ?? ThemeMode.system,
      language: switch (saved.getString(_language)) {
        null => const Locale('en'),
        _phone => null,
        final code => Locale(code),
      },
    );
  }
}

const _look = 'look', _language = 'language', _phone = 'phone';

class SettingsNotifier extends Notifier<Settings> {
  SettingsNotifier([this._saved = const Settings()]);

  final Settings _saved;

  @override
  Settings build() => _saved;

  Future<void> setLook(ThemeMode look) async {
    state = Settings(look: look, language: state.language);
    (await SharedPreferences.getInstance()).setString(_look, look.name);
  }

  Future<void> setLanguage(Locale? language) async {
    state = Settings(look: state.look, language: language);
    (await SharedPreferences.getInstance()).setString(_language, language?.languageCode ?? _phone);
  }
}

final settingsProvider = NotifierProvider<SettingsNotifier, Settings>(SettingsNotifier.new);
