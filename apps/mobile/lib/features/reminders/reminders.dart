import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api.dart';
import '../../core/notes.dart';
import '../../core/push.dart';
import '../../core/session.dart';
import '../../ui/marks.dart';
import '../posts/posts_data.dart';
import '../widget/pictures.dart';

/// A reminder this phone gives itself.
class Reminder {
  const Reminder(this.id, this.at, this.facts);

  final int id;
  final DateTime at;
  final Json facts;
}

class Reminders {
  const Reminders(this.planned, this.waiting);

  final List<Reminder> planned;

  /// All that still wait for the person, also those whose time has passed.
  final Set<int> waiting;
}

/// The reminders the phone has to give while the server cannot send pushes to it.
final remindersProvider = FutureProvider<Reminders>((ref) async {
  final push = await ref.watch(pushProvider.future);
  if (ref.watch(sessionProvider).state != SessionState.signedIn || push.reaches) {
    return const Reminders([], {});
  }
  final posts = await ref.watch(comingPostsProvider.future);
  if (posts.every((p) => p.turns.isEmpty)) return const Reminders([], {});
  final me = await ref.watch(meProvider.future),
      workspace = await ref.watch(workspaceProvider.future);
  final t = ref.watch(stringsProvider), now = DateTime.now();
  final planned = <Reminder>[], waiting = <int>{};
  // The iPhone keeps 64 of them at most.
  for (final post in posts.where((p) => p.authorId == me.id).take(40)) {
    for (final o in post.turns) {
      final id = Notes.idOf('${post.id} ${o.channelId}'), at = post.timeOf(o);
      waiting.add(id);
      if (at == null || !at.isAfter(now)) continue;
      final cover = post.cover;
      planned.add(
        Reminder(id, at, {
          'type': 'post_reminder',
          'path': '/ready/${post.id}?channel=${o.channelId}',
          'workspace_id': workspace.id,
          'at': at.millisecondsSinceEpoch,
          'title': t.noteTurn(networkName(o.platform)),
          'body': t.noteTurnText,
          'ready': t.getReady,
          'later': t.in30,
          'cover': cover == null ? null : await coverFile(ref.watch(apiProvider), cover),
        }),
      );
    }
  }
  return Reminders(planned, waiting);
});

/// Plans what is new or moved and takes back what is gone.
Future<void> keepReminders(Reminders wanted) async {
  final planned = {for (final r in wanted.planned) r.id: r}, there = <int, String>{};
  for (final p in await Notes.plugin.pendingNotificationRequests()) {
    final facts = Notes.factsOf(p.payload);
    if (facts['type'] != 'post_reminder') continue;
    // "In 30 min" from the notification itself, of a post that still waits.
    final snoozed = facts['snoozed'] == true && wanted.waiting.contains(p.id);
    if (planned.containsKey(p.id) || snoozed) {
      there[p.id] = p.payload!;
    } else {
      await Notes.plugin.cancel(id: p.id);
    }
  }
  for (final r in planned.values) {
    if (there[r.id] != jsonEncode(r.facts)) await Notes.plan(r.id, r.at, r.facts);
  }
}

Future<void> dropReminders() => keepReminders(const Reminders([], {}));
