import 'dart:convert';
import 'dart:io';
import 'dart:ui';

import 'package:flutter_local_notifications/flutter_local_notifications.dart';
// Only its fixed zone is used: a reminder is a moment, and moments need no zone data.
// ignore: depend_on_referenced_packages
import 'package:timezone/timezone.dart' show TZDateTime, UTC;

import '../l10n/strings.dart';
import 'api.dart';

/// Whether this phone lets the app show notifications.
enum Allowed { unasked, no, yes }

/// The phone's own notifications. Pushes shown while the app is open come through here too.
abstract final class Notes {
  static final plugin = FlutterLocalNotificationsPlugin();

  /// The same names as in the server's messages (services/notifications/postmovo_push.go).
  static const updates = 'updates', reminders = 'reminders';
  static const later = 'later', _ready = 'ready';
  static bool _started = false;

  static Future<void> start(Strings t, void Function(Json) onOpen) async {
    await plugin.initialize(
      settings: InitializationSettings(
        android: const AndroidInitializationSettings('ic_note'),
        iOS: DarwinInitializationSettings(
          requestAlertPermission: false,
          requestBadgePermission: false,
          requestSoundPermission: false,
          notificationCategories: [
            DarwinNotificationCategory(
              reminders,
              actions: [
                DarwinNotificationAction.plain(
                  _ready,
                  t.getReady,
                  options: {DarwinNotificationActionOption.foreground},
                ),
                DarwinNotificationAction.plain(later, t.in30),
              ],
            ),
          ],
        ),
      ),
      onDidReceiveNotificationResponse: (r) => onOpen(factsOf(r.payload)),
      onDidReceiveBackgroundNotificationResponse: noteInBackground,
    );
    final android = plugin
        .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>();
    for (final (id, name) in [(updates, t.updatesChannel), (reminders, t.remindersChannel)]) {
      await android?.createNotificationChannel(
        AndroidNotificationChannel(id, name, importance: Importance.high),
      );
    }
    // A change of language comes here again; the tap that started the app counts once.
    if (_started) return;
    _started = true;
    final start = await plugin.getNotificationAppLaunchDetails();
    if (start?.didNotificationLaunchApp ?? false) {
      onOpen(factsOf(start!.notificationResponse?.payload));
    }
  }

  static Json factsOf(String? payload) {
    try {
      final facts = jsonDecode(payload ?? '');
      return facts is Json ? facts : const {};
    } on FormatException {
      return const {};
    }
  }

  static Future<bool> allowed() async => Platform.isIOS
      ? (await plugin
                    .resolvePlatformSpecificImplementation<IOSFlutterLocalNotificationsPlugin>()
                    ?.checkPermissions())
                ?.isEnabled ??
            false
      : await plugin
                .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>()
                ?.areNotificationsEnabled() ??
            false;

  static Future<bool> ask() async => Platform.isIOS
      ? await plugin
                .resolvePlatformSpecificImplementation<IOSFlutterLocalNotificationsPlugin>()
                ?.requestPermissions(alert: true, badge: true, sound: true) ??
            false
      : await plugin
                .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>()
                ?.requestNotificationsPermission() ??
            false;

  /// Shows a push that arrived while the app is open.
  static Future<void> show(String title, String body, Json facts) => plugin.show(
    id: idOf('${facts['notification_id']}'),
    title: title,
    body: body,
    payload: jsonEncode(facts),
    notificationDetails: NotificationDetails(
      android: _android(facts['type'] == 'post_reminder' ? reminders : updates),
      iOS: const DarwinNotificationDetails(),
    ),
  );

  /// From Android 12 on, exact alarms are kept for clocks and calendars: there a reminder of the
  /// phone itself may come late, the later the longer ago it was planned.
  static Future<void> plan(int id, DateTime at, Json facts) async {
    final cover = facts['cover'] as String?;
    final exact =
        await plugin
            .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>()
            ?.canScheduleExactNotifications() ??
        false;
    return plugin.zonedSchedule(
      id: id,
      title: facts['title'] as String,
      body: facts['body'] as String,
      payload: jsonEncode(facts),
      scheduledDate: TZDateTime.from(at, UTC),
      androidScheduleMode: exact
          ? AndroidScheduleMode.exactAllowWhileIdle
          : AndroidScheduleMode.inexactAllowWhileIdle,
      notificationDetails: NotificationDetails(
        android: _android(
          reminders,
          cover: cover,
          actions: [
            AndroidNotificationAction(_ready, facts['ready'] as String, showsUserInterface: true),
            AndroidNotificationAction(later, facts['later'] as String),
          ],
        ),
        iOS: DarwinNotificationDetails(
          categoryIdentifier: reminders,
          attachments: [if (cover != null) DarwinNotificationAttachment(cover)],
        ),
      ),
    );
  }

  static AndroidNotificationDetails _android(
    String channel, {
    String? cover,
    List<AndroidNotificationAction>? actions,
  }) => AndroidNotificationDetails(
    channel,
    channel,
    importance: Importance.high,
    priority: Priority.high,
    color: const Color(0xFF612BD3),
    styleInformation: const BigTextStyleInformation(''),
    largeIcon: cover == null ? null : FilePathAndroidBitmap(cover),
    actions: actions,
  );

  /// The same number for the same words on every start of the app.
  static int idOf(String words) =>
      utf8.encode(words).fold(0x811c9dc5, (h, b) => ((h ^ b) * 0x01000193) & 0xffffffff) &
      0x7fffffff;
}

/// "In 30 min" on a reminder, without opening the app.
@pragma('vm:entry-point')
Future<void> noteInBackground(NotificationResponse answer) async {
  if (answer.actionId != Notes.later || answer.id == null) return;
  DartPluginRegistrant.ensureInitialized();
  final facts = Notes.factsOf(answer.payload);
  if (facts['path'] == null) return;
  final at = DateTime.now().add(const Duration(minutes: 30));
  await Notes.plan(answer.id!, at, {...facts, 'snoozed': true});
}
