import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../posts/posts_data.dart';
import 'account_data.dart';

final notesProvider = FutureProvider.autoDispose<List<Note>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future), api = ref.watch(apiProvider);
  final answer = await api.get('/notifications', {'workspace_id': workspace.id, 'limit': 50});
  final notes = [
    for (final i in (answer['items'] as List? ?? const []).cast<Json>())
      Note(i, _facts(i['payload_json'])),
  ];
  // Seen is read. The dots stay for as long as this list is open.
  if (notes.any((n) => n.unread)) {
    await api.post('/notifications/read', {'workspace_id': workspace.id, 'all': true});
    ref.invalidate(unreadProvider);
  }
  return notes;
});

Json _facts(Object? raw) {
  try {
    final facts = raw is String ? jsonDecode(raw) : raw;
    return facts is Json ? facts : const {};
  } on FormatException {
    return const {};
  }
}

class NotificationsPage extends ConsumerWidget {
  const NotificationsPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = context.t, state = ref.watch(notesProvider), notes = state.value;
    final days = <DateTime, List<Note>>{};
    for (final n in notes ?? const <Note>[]) {
      (days[n.at.day0] ??= []).add(n);
    }
    return PmPage(
      bar: NavBar(
        title: t.notifications,
        close: true,
        end: RoundButton(
          'settings',
          label: t.notificationSettings,
          onTap: () => context.push('/settings'),
        ),
      ),
      gap: 0,
      onRefresh: () => ref.refresh(notesProvider.future),
      children: [
        if (notes == null)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(notesProvider))
              : const Skeleton([80, 80, 80])
        else if (notes.isEmpty)
          EmptyBox(icon: 'bell', title: t.noNotifications, text: t.noNotificationsText),
        for (final MapEntry(key: day, value: own) in days.entries) ...[
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: Text(context.dayWord(day), style: Ty.subS.on(context.c.ink2)),
          ),
          RowCard([for (final n in own) _NoteRow(n)]),
          const SizedBox(height: 22),
        ],
      ],
    );
  }
}

class _NoteRow extends StatelessWidget {
  const _NoteRow(this.note);

  final Note note;

  @override
  Widget build(BuildContext context) {
    final c = context.c, look = _look(context, note);
    final (ink, ground) = switch (look.mood) {
      _Mood.good => (c.ok, c.okSoft),
      _Mood.bad => (c.bad, c.badSoft),
      _Mood.plain => (c.brandText, c.soft),
    };
    final open = switch (look.path) {
      null => null,
      '/posts' => () => context.go('/posts'),
      final path => () => context.push(path),
    };
    return Press(
      onTap: open,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 13),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: 12,
          children: [
            IconTile(look.icon, color: ink, ground: ground, size: 40),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    spacing: 6,
                    children: [
                      Expanded(child: Text(look.title, style: Ty.subS.on(c.ink))),
                      Text(context.clock(note.at), style: Ty.cap.on(c.ink3)),
                      if (note.unread)
                        Rise.pop(
                          order: 5,
                          child: Container(
                            width: 8,
                            height: 8,
                            decoration: BoxDecoration(shape: BoxShape.circle, color: c.brand),
                          ),
                        ),
                    ],
                  ),
                  if (look.text.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: Text(
                        look.text,
                        maxLines: 3,
                        overflow: TextOverflow.ellipsis,
                        style: Ty.sub.on(c.ink3),
                      ),
                    ),
                  if (look.key != null)
                    Padding(
                      padding: const EdgeInsets.only(top: 4),
                      child: SmallButton(
                        look.key!,
                        kind: look.mood == _Mood.bad ? Kind.danger : Kind.primary,
                        onTap: open,
                      ),
                    ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

enum _Mood { good, bad, plain }

class _Look {
  const _Look(this.icon, this.mood, this.title, this.text, {this.path, this.key});

  final String icon, title, text;
  final _Mood mood;
  final String? path, key;
}

/// The server names events in its own words; here they get the app's words and the page that helps.
_Look _look(BuildContext context, Note n) {
  final t = context.t, f = n.facts, network = networkName(f['provider'] as String? ?? '');
  String names(String key) => (f[key] as List? ?? const []).join(', ');
  final post = n.postId == null ? null : '/post/${n.postId}';
  final channel = n.channelId == null ? '/channels' : '/channels/${n.channelId}/sign-in';
  final comment = n.commentId == null ? null : '/community/${n.commentId}';
  final who = f['author_name'] as String? ?? '', label = f['account_label'] as String? ?? '';
  final held = label.isEmpty && network.isEmpty
      ? ''
      : t.noteSignedOutText(label.isEmpty ? network : label);
  if (n.type == 'post_reminder' && n.postId != null) {
    return _Look(
      'bell',
      _Mood.plain,
      t.noteTurn(network),
      t.noteTurnText,
      path: '/ready/${n.postId}?channel=${n.channelId}',
      key: t.getReady,
    );
  }
  if (n.type == 'free_slots') {
    return _Look(
      'calendar-days',
      _Mood.plain,
      t.noteSlots((f['count'] as num?)?.toInt() ?? 1),
      t.noteSlotsText,
      path: '/posts',
    );
  }
  return switch (n.title) {
    'Publication completed' => _Look(
      'check',
      _Mood.good,
      t.noteLive,
      names('successful_destinations').isEmpty
          ? ''
          : t.noteLiveOn(names('successful_destinations')),
      path: post,
    ),
    'Publication needs attention' => _Look(
      'triangle-alert',
      _Mood.bad,
      t.noteFailed,
      names('failed_destinations').isEmpty ? '' : t.noteFailedOn(names('failed_destinations')),
      path: post,
      key: t.fix,
    ),
    'Scheduled publication at risk' => _Look(
      'triangle-alert',
      _Mood.bad,
      t.noteRisk,
      held,
      path: channel,
      key: t.signIn,
    ),
    'Connected account needs attention' => _Look(
      'triangle-alert',
      _Mood.bad,
      network.isEmpty ? t.prefSignedOut : t.noteSignedOut(network),
      held,
      path: channel,
      key: t.signIn,
    ),
    'New engagement' => _Look(
      'message-circle',
      _Mood.plain,
      t.noteComment,
      who.isEmpty ? '' : t.noteCommentBy(who, network),
      path: comment,
    ),
    'New mention' => _Look(
      'message-circle',
      _Mood.plain,
      t.noteMention,
      who.isEmpty ? '' : t.noteCommentBy(who, network),
      path: comment,
    ),
    'Reply failed' => _Look(
      'triangle-alert',
      _Mood.bad,
      t.noteReplyFailed,
      t.noteReplyFailedText,
      path: comment,
    ),
    _ => _Look(
      n.type == 'post_review' ? 'circle-check' : 'bell',
      _Mood.plain,
      n.title,
      n.body,
      path: n.type == 'post_review' && f['state'] == 'pending' ? '/approvals' : post,
      key: n.type == 'post_review' && f['state'] == 'pending' ? t.lookAtIt : null,
    ),
  };
}
