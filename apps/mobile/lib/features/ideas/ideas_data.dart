import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../models/post.dart';
import '../compose/kept.dart';

/// A note for later. The title and the body are what the web app shows for it.
class Idea {
  const Idea({
    required this.raw,
    required this.id,
    required this.revision,
    required this.title,
    required this.body,
    required this.mediaIds,
    required this.createdAt,
    required this.postId,
    this.kept,
  });

  final Json raw;
  final String id, title, body;
  final int revision;
  final List<String> mediaIds;
  final DateTime createdAt;
  final String? postId;

  /// Still on this phone only, or not like this on the server.
  final Kept? kept;

  factory Idea.ofKept(Kept kept) => Idea(
    raw: kept.raw,
    id: kept.key,
    revision: 0,
    title: kept.raw['title'] as String? ?? '',
    body: kept.raw['body'] as String? ?? '',
    mediaIds: const [],
    createdAt: kept.saved == null
        ? kept.changedAt
        : DateTime.parse(kept.saved!['created_at'] as String).toLocal(),
    postId: null,
    kept: kept,
  );

  String get text => [title, body].where((s) => s.isNotEmpty).join('\n\n');

  factory Idea.of(Json j) {
    final note = (j['text'] as String? ?? '').trim(),
        draft = (j['draft_text'] as String? ?? '').trim();
    final lines = (note.isEmpty ? draft : note).split('\n'), rest = lines.skip(1).join('\n').trim();
    final from = [
      j['source_excerpt'],
      j['source_url'],
    ].whereType<String>().where((s) => s.trim().isNotEmpty);
    final empty = note.isEmpty && draft.isEmpty;
    return Idea(
      raw: j,
      id: j['id'] as String,
      revision: j['revision'] as int? ?? 0,
      title: empty ? from.firstOrNull?.trim() ?? '' : lines.first.trim(),
      body: note.isNotEmpty && draft.isNotEmpty ? draft : rest,
      mediaIds: (j['media_ids'] as List? ?? const []).cast<String>(),
      createdAt: DateTime.parse(j['created_at'] as String).toLocal(),
      postId: (j['publication_id'] as String? ?? '').isEmpty ? null : j['publication_id'] as String,
    );
  }

  /// The whole note again, with what changed: the server replaces everything it holds.
  static Json input(
    String workspaceId, {
    Idea? old,
    required String title,
    required String body,
    required List<String> mediaIds,
  }) => {
    for (final key in [
      'source_author',
      'source_excerpt',
      'source_url',
      'planned_date',
      'voice_profile_id',
      'reference_ids',
    ])
      if (old?.raw[key] != null) key: old!.raw[key],
    if (old != null) 'expected_revision': old.revision,
    'workspace_id': workspaceId,
    'text': title,
    'draft_text': body,
    'media_ids': mediaIds,
  };
}

/// "Unsorted" has no id; the other columns are the ones of the board on the web.
class IdeaGroup {
  const IdeaGroup(this.id, this.name, this.ideas);

  final String id, name;
  final List<Idea> ideas;
}

class IdeaBoard {
  const IdeaBoard(this.all, this.groups, this.media);

  final List<Idea> all;
  final List<IdeaGroup> groups;

  /// As the server sent it, because a post made from an idea takes it over.
  final Map<String, Json> media;

  Media? cover(Idea idea) {
    final raw = idea.mediaIds.map((id) => media[id]).nonNulls.firstOrNull;
    return raw == null ? null : Media.of(raw);
  }

  String groupOf(Idea idea) => groups.where((g) => g.ideas.contains(idea)).firstOrNull?.id ?? '';
}

final ideasProvider = FutureProvider<IdeaBoard>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future), api = ref.watch(apiProvider);
  final (notes, board) = await (
    api.get('/scratchpad', {'workspace_id': workspace.id, 'limit': 100}),
    api.get('/idea-board', {'workspace_id': workspace.id}),
  ).wait;
  final all = [for (final n in notes['items'] as List? ?? const []) Idea.of(n as Json)]
    ..sort((a, b) => b.createdAt.compareTo(a.createdAt));
  final places = {
    for (final p in (board['placements'] as List? ?? const []).cast<Json>())
      p['item_id'] as String: p,
  };
  final columns = (board['groups'] as List? ?? const []).cast<Json>()
    ..sort((a, b) => (a['position'] as int).compareTo(b['position'] as int));
  final known = {for (final g in columns) g['id'] as String};
  final wanted = {for (final idea in all) ...idea.mediaIds};
  final media = wanted.isEmpty
      ? const <Json>[]
      : await api
            .get('/media/metadata', {
              'workspace_id': workspace.id,
              'media_ids': wanted.take(100).join(','),
            })
            .then((r) => (r['media'] as List).cast<Json>(), onError: (_) => const <Json>[]);
  return IdeaBoard(
    all,
    [
      IdeaGroup('', '', all.where((i) => !known.contains(places[i.id]?['group_id'])).toList()),
      for (final g in columns)
        IdeaGroup(
          g['id'] as String,
          g['name'] as String,
          all.where((i) => places[i.id]?['group_id'] == g['id']).toList(),
        ),
    ],
    {for (final m in media) m['id'] as String: m},
  );
});

/// Puts an idea at the end of a group; "" takes it out of all groups.
Future<void> placeIdeaAt(Api api, String workspaceId, String id, String group) async {
  final board = group.isEmpty
      ? const <String, dynamic>{}
      : await api.get('/idea-board', {'workspace_id': workspaceId});
  final there = [
    for (final p in (board['placements'] as List? ?? const []).cast<Json>())
      if (p['group_id'] == group && p['item_id'] != id) p,
  ]..sort((a, b) => (a['position'] as int? ?? 0).compareTo(b['position'] as int? ?? 0));
  await api.post('/idea-board/place', {
    'workspace_id': workspaceId,
    'group_id': group,
    'item_ids': [for (final p in there) p['item_id'], id],
  });
}
