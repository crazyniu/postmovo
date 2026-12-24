import 'dart:async';
import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:package_info_plus/package_info_plus.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../features/posts/posts_data.dart';
import '../features/widget/today_widget.dart';
import '../l10n/strings.dart';
import 'api.dart';
import 'doors.dart';
import 'notes.dart';
import 'session.dart';
import 'settings.dart';

/// The Firebase project of the app. Builds without these values run without pushes.
abstract final class _Firebase {
  static const project = String.fromEnvironment('POSTMOVO_FIREBASE_PROJECT'),
      sender = String.fromEnvironment('POSTMOVO_FIREBASE_SENDER'),
      androidApp = String.fromEnvironment('POSTMOVO_FIREBASE_ANDROID_APP'),
      androidKey = String.fromEnvironment('POSTMOVO_FIREBASE_ANDROID_KEY'),
      iosApp = String.fromEnvironment('POSTMOVO_FIREBASE_IOS_APP'),
      iosKey = String.fromEnvironment('POSTMOVO_FIREBASE_IOS_KEY');

  static FirebaseOptions? get options {
    final app = Platform.isIOS ? iosApp : androidApp, key = Platform.isIOS ? iosKey : androidKey;
    if ([project, sender, app, key].any((v) => v.isEmpty)) return null;
    return FirebaseOptions(
      apiKey: key,
      appId: app,
      messagingSenderId: sender,
      projectId: project,
      iosBundleId: 'com.postmovo.app',
    );
  }
}

/// The words of the language the app runs in, for places without a page.
final stringsProvider = Provider<Strings>((ref) {
  final own = ref.watch(settingsProvider.select((s) => s.language));
  return lookupStrings(
    basicLocaleListResolution([
      ?own,
      ...WidgetsBinding.instance.platformDispatcher.locales,
    ], Strings.supportedLocales),
  );
});

class PushState {
  const PushState({this.offered = false, this.allowed = Allowed.unasked, this.reaches = false});

  /// This server and this build can send pushes.
  final bool offered;
  final Allowed allowed;

  /// The server knows this phone: it sends the reminders, the phone plans none itself.
  final bool reaches;
}

class PushNotifier extends AsyncNotifier<PushState> {
  static const _asked = 'notifications_asked';
  static bool _firebase = false;

  @override
  Future<PushState> build() async {
    final session = ref.watch(sessionProvider);
    if (session.state != SessionState.signedIn) return const PushState();
    // A new language registers the phone again.
    ref.watch(stringsProvider);
    final api = ref.watch(apiProvider);
    final allowed = await _allowed();
    if (_Firebase.options == null) return PushState(allowed: allowed);
    try {
      final offered = (await api.get('/notifications/push'))['available'] == true;
      if (!offered) return PushState(allowed: allowed);
      if (!_firebase) {
        await Firebase.initializeApp(options: _Firebase.options);
        _firebase = true;
      }
      _listen();
      return PushState(
        offered: true,
        allowed: allowed,
        reaches: allowed == Allowed.yes && await _register(),
      );
    } on Exception {
      // Without a connection, or on a phone without Google's services, the reminders stay local.
      return PushState(allowed: allowed);
    }
  }

  static Future<Allowed> _allowed() async {
    if (await Notes.allowed()) return Allowed.yes;
    final asked = (await SharedPreferences.getInstance()).getBool(_asked) ?? false;
    return asked ? Allowed.no : Allowed.unasked;
  }

  /// Firebase answers with its ID of this installation; the server sends to that.
  Future<bool> _register() async {
    final messaging = FirebaseMessaging.instance;
    if (Platform.isIOS && await messaging.getAPNSToken() == null) return false;
    final known = messaging.onRegistered.first.timeout(const Duration(seconds: 20));
    known.ignore();
    await messaging.register();
    await _tell(await known);
    return true;
  }

  Future<void> _tell(String installation) async =>
      ref.read(apiProvider).put('/notifications/push/device', {
        'installation_id': installation,
        'platform': Platform.isIOS ? 'ios' : 'android',
        'language': ref.read(stringsProvider).localeName,
        'app_version': (await PackageInfo.fromPlatform()).version,
      });

  void _listen() {
    final messaging = FirebaseMessaging.instance;
    final all = [
      FirebaseMessaging.onMessageOpenedApp.listen((m) => openFrom(ref, m.data)),
      FirebaseMessaging.onMessage.listen((m) {
        ref.invalidate(unreadProvider);
        postsChanged(ref);
        final note = m.notification;
        // The iPhone shows it by itself, see below.
        if (note != null && Platform.isAndroid) {
          unawaited(Notes.show(note.title ?? '', note.body ?? '', m.data));
        }
      }),
    ];
    ref.onDispose(() {
      for (final one in all) {
        one.cancel();
      }
    });
    FirebaseMessaging.onBackgroundMessage(pushInBackground);
    unawaited(
      messaging.setForegroundNotificationPresentationOptions(alert: true, badge: true, sound: true),
    );
    unawaited(messaging.getInitialMessage().then((m) => m == null ? null : openFrom(ref, m.data)));
  }

  /// Shows the system's question. The person has read before why.
  Future<bool> ask() async {
    final yes = await Notes.ask();
    (await SharedPreferences.getInstance()).setBool(_asked, true);
    ref.invalidateSelf();
    return yes;
  }

  /// "Not now" counts as asked: the settings page still has it.
  Future<void> leave() async {
    (await SharedPreferences.getInstance()).setBool(_asked, true);
    ref.invalidateSelf();
  }

  /// The phone leaves Firebase even when the server could not be told.
  static Future<void> forget() async {
    if (_firebase) await FirebaseMessaging.instance.unregister().catchError((_) {});
  }
}

final pushProvider = AsyncNotifierProvider<PushNotifier, PushState>(PushNotifier.new);

void openFrom(Ref ref, Json facts) => ref
    .read(doorsProvider.notifier)
    .open(facts['path'] as String?, workspaceId: facts['workspace_id'] as String?);

/// A push while the app is closed: the system shows it, and the widget gets the news.
@pragma('vm:entry-point')
Future<void> pushInBackground(RemoteMessage _) async {
  WidgetsFlutterBinding.ensureInitialized();
  await refreshTodayWidget();
}
