import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api.dart';
import '../../core/session.dart';

/// One comment, answer or mention from a network.
class Comment {
  const Comment(this.raw);

  final Json raw;

  String get id => raw['id'] as String;
  String get platform => raw['platform'] as String;
  String get body => raw['body'] as String? ?? '';
  String get avatar => raw['author_avatar_url'] as String? ?? '';
  String get channelId => raw['social_account_id'] as String;
  String get remoteId => raw['remote_id'] as String? ?? '';
  String get parentId => raw['parent_remote_id'] as String? ?? '';
  String get ownName => raw['account_username'] as String? ?? '';
  String? get postId => _some('publication_id');
  String? get postUrl => _some('provider_post_url');
  String? get reply => _some('reply_body');
  String get replyState => raw['reply_operation_state'] as String? ?? '';
  bool get ours => raw['is_ours'] == true;
  bool get hidden => raw['hidden'] == true;
  bool get liked => raw['liked'] == true;
  bool get open => !ours && raw['read_at'] == null;
  bool can(String action) => raw['can_$action'] == true;

  String get author => [raw['author_handle'], raw['author_name']]
      .whereType<String>()
      .firstWhere((s) => s.isNotEmpty, orElse: () => '…')
      .replaceFirst(RegExp('^@'), '');

  String get postText => (_some('publication_title') ?? _some('publication_excerpt') ?? '')
      .replaceAll(RegExp(r'\s+'), ' ');
  DateTime get at =>
      DateTime.parse(_some('remote_created_at') ?? raw['created_at'] as String).toLocal();
  String get postKey => _some('rendition_id') ?? postId ?? id;

  String? _some(String key) => switch (raw[key]) {
    final String s when s.trim().isNotEmpty && !s.startsWith('0001-') => s,
    _ => null,
  };
}

class CommentPageOf {
  const CommentPageOf(this.items, this.total, this.troubled);

  final List<Comment> items;
  final int total;

  /// Channels whose comments cannot be read until they are signed in again.
  final Set<String> troubled;
}

/// `waiting`: nobody has answered or ticked them off. `all`: everything, ours included.
final commentsProvider = FutureProvider.family<CommentPageOf, bool>((ref, waiting) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/engagement', {
    'workspace_id': workspace.id,
    if (waiting) 'unread_only': true,
    'limit': 100,
  });
  final rows = [for (final i in answer['items'] as List? ?? const []) Comment(i as Json)];
  return CommentPageOf(
    waiting ? rows.where((r) => r.open).toList() : rows,
    answer['total'] as int? ?? rows.length,
    {
      for (final s in (answer['sync_states'] as List? ?? const []).cast<Json>())
        if ((s['feed'] ?? 'comments') == 'comments' && s['status'] == 'permission_required')
          s['social_account_id'] as String,
    },
  );
});

/// The comment with what was said before it, oldest first.
final threadProvider = FutureProvider.autoDispose.family<List<Comment>, String>((ref, id) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/engagement/$id', {
    'workspace_id': workspace.id,
  });
  return [
    for (final p in answer['parents'] as List? ?? const []) Comment(p as Json),
    Comment(answer['item'] as Json),
  ];
});

/// Texts saved on the web for the questions that always come back.
final savedRepliesProvider = FutureProvider<List<(String, String)>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/saved-replies', {'workspace_id': workspace.id});
  return [
    for (final r in (answer['replies'] as List? ?? const []).cast<Json>())
      (r['title'] as String, r['body'] as String),
  ];
});

Future<void> markComments(WidgetRef ref, List<String> ids, {required bool done}) async {
  final workspace = await ref.read(workspaceProvider.future);
  await ref.read(apiProvider).post('/engagement/state', {
    'workspace_id': workspace.id,
    'ids': ids,
    'read': done,
  });
}

Future<void> actOnComment(WidgetRef ref, String id, String action, {String? message}) async {
  final workspace = await ref.read(workspaceProvider.future);
  await ref.read(apiProvider).post('/engagement/$id/actions', {
    'workspace_id': workspace.id,
    'action': action,
    'message': ?message,
    'client_operation_id': '$id-$action-${DateTime.now().millisecondsSinceEpoch}',
  });
}
