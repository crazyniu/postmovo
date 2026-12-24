import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:home_widget/home_widget.dart';

import '../features/reminders/reminders.dart';
import '../features/widget/today_widget.dart';
import '../l10n/strings.dart';
import 'doors.dart';
import 'notes.dart';
import 'push.dart';
import 'session.dart';

/// What the app keeps in step on the phone while it runs: its address for pushes, the reminders
/// the phone gives itself, the widget, and the ways in from all three.
final upkeepProvider = Provider<void>((ref) {
  ref
    ..watch(doorsProvider)
    ..listen<Strings>(stringsProvider, (_, t) {
      unawaited(Notes.start(t, (facts) => openFrom(ref, facts)).catchError((_) {}));
    }, fireImmediately: true)
    ..listen(sessionProvider.select((s) => s.state), (_, state) {
      if (state != SessionState.signedOut) return;
      unawaited(PushNotifier.forget());
      unawaited(dropReminders().catchError((_) {}));
      unawaited(emptyTodayWidget(ref.read(stringsProvider)).catchError((_) {}));
    })
    ..listen(remindersProvider, (_, turns) {
      if (turns case AsyncData(:final value) when !turns.isLoading) {
        unawaited(keepReminders(value).catchError((_) {}));
      }
    })
    ..listen(todayProvider, (_, today) {
      if (today case AsyncData(:final value) when !today.isLoading) {
        unawaited(showToday(value).catchError((_) {}));
      }
    });
  // The widget's group must be known before the first word goes to it.
  final clicks = Stream.fromFuture(prepareTodayWidget())
      .asyncExpand((_) => HomeWidget.launches((uri) => uri))
      .listen((uri) {
        // The iPhone's addresses carry the plugin's own mark.
        final query = uri.query
            .split('&')
            .where((q) => q.isNotEmpty && q != 'homeWidget')
            .join('&');
        final path = query.isEmpty ? uri.path : '${uri.path}?$query';
        unawaited(ref.read(doorsProvider.notifier).open(path));
      }, onError: (_) {});
  ref.onDispose(clicks.cancel);
});
