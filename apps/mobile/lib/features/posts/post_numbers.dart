import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api.dart';
import '../../core/session.dart';

/// Why a channel shows no numbers.
enum Missing { first, quiet, later, notPublic, signIn, never, gone }

/// What one channel reports about a post.
class ChannelNumbers {
  const ChannelNumbers({
    this.seen,
    this.byImpressions = false,
    this.figures = const {},
    this.missing,
    this.at,
  });

  /// How often the post was seen, in the count its network uses.
  final int? seen;
  final bool byImpressions;

  /// `likes`, `comments`, `shares` and `saves`, as far as the network tells them.
  final Map<String, int> figures;
  final Missing? missing;
  final DateTime? at;

  factory ChannelNumbers.of(Json j) {
    final told = <String, int>{
      for (final e in (j['metrics'] as Json? ?? const {}).entries)
        if (e.value is num) e.key: (e.value as num).round(),
    };
    int? sum(Iterable<int?> values) =>
        values.nonNulls.isEmpty ? null : values.nonNulls.fold<int>(0, (all, value) => all + value);
    final visibility = j['visibility'] as Json?;
    return ChannelNumbers(
      seen:
          (visibility?['value'] as num?)?.round() ??
          told['views'] ??
          told['impressions'] ??
          told['reach'],
      byImpressions: visibility == null
          ? told['views'] == null && told['impressions'] != null
          : visibility['metric'] == 'impressions',
      figures: {
        'likes': ?(told['likes'] ?? told['reactions']),
        'comments': ?(told['comments'] ?? told['replies']),
        // A repost or a quote passes the post on as a share does.
        'shares': ?sum([told['shares'] ?? told['report_shares'], told['reposts'], told['quotes']]),
        'saves': ?told['saves'],
      },
      missing: _missing(j, told.isNotEmpty),
      at: DateTime.tryParse(j['collected_at'] as String? ?? '')?.toLocal(),
    );
  }

  static Missing? _missing(Json j, bool told) {
    if (j['error_code'] == 'post_not_public') return Missing.notPublic;
    if (told && j['status'] != 'not_found') return null;
    return switch (j['status']) {
      'ok' => Missing.quiet,
      'permission_required' =>
        const {'feature_disabled', 'provider_readiness_blocked'}.contains(j['error_code'])
            ? Missing.never
            : Missing.signIn,
      'unsupported' => Missing.never,
      // One that was never read may only be too new for its network to find.
      'not_found' => j['collected_at'] == null ? Missing.quiet : Missing.gone,
      'rate_limited' || 'failed' => Missing.later,
      _ => Missing.first,
    };
  }
}

/// What a published post brought so far.
class PostNumbers {
  const PostNumbers(this.byOutlet, {this.comments = 0, this.unanswered = 0});

  /// By the outlet's ID.
  final Map<String, ChannelNumbers> byOutlet;
  final int comments, unanswered;

  Iterable<ChannelNumbers> get _told => byOutlet.values.where((n) => n.missing == null);

  /// Only counts are added up; an average of averages would say nothing.
  Map<String, int> get totals {
    final all = <String, int>{};
    for (final n in _told) {
      if (n.seen case final int seen) all['seen'] = (all['seen'] ?? 0) + seen;
      n.figures.forEach((key, value) => all[key] = (all[key] ?? 0) + value);
    }
    return all;
  }

  /// Every network that tells how often the post was seen counts impressions.
  bool get byImpressions =>
      _told.any((n) => n.seen != null) &&
      _told.where((n) => n.seen != null).every((n) => n.byImpressions);

  DateTime? get at => byOutlet.values
      .map((n) => n.at)
      .nonNulls
      .fold(null, (last, at) => last == null || at.isAfter(last) ? at : last);
}

/// By the post's ID. Read again by itself while the networks are being asked.
final postNumbersProvider = FutureProvider.autoDispose.family<PostNumbers?, String>((
  ref,
  id,
) async {
  final workspace = await ref.watch(workspaceProvider.future), api = ref.watch(apiProvider);
  final (numbers, talk) = await (
    api.get('/analytics/publications/$id', {'workspace_id': workspace.id}),
    api.get('/engagement', {'workspace_id': workspace.id, 'publication_id': id, 'limit': 100}),
  ).wait;
  if (numbers['refreshing'] == true) {
    final again = Timer(const Duration(seconds: 5), ref.invalidateSelf);
    ref.onDispose(again.cancel);
  }
  final comments = (talk['items'] as List? ?? const []).cast<Json>();
  return PostNumbers(
    {
      for (final row in (numbers['renditions'] as List? ?? const []).cast<Json>())
        if (row['rendition_id'] case final String outlet) outlet: ChannelNumbers.of(row),
    },
    comments: comments.length,
    unanswered: comments.where((r) => r['read_at'] == null).length,
  );
});
