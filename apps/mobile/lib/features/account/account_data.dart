import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import '../plans/plans_data.dart';

/// What the workspace has bought and how much of it is in use.
class Plan {
  const Plan(this.raw);

  final Json raw;

  Json get _limits => raw['limits'] as Json? ?? const {};
  Json get _trial => raw['trial'] as Json? ?? const {};

  /// An own server without plans has nothing to sell.
  bool get sold => raw['enabled'] == true;
  String get name => raw['plan'] as String? ?? 'free';

  /// Nothing goes out until a plan is picked, for the first time or after the last one ended.
  bool get none => name == 'none';
  bool get free => name == 'free' && !onTrial;

  /// A plan somebody at PostMovo gave: nothing is paid, and there is nothing to choose.
  bool get given => !free && !none && !onTrial && !subscribed;
  bool get canManage => raw['can_manage'] == true;
  int get people => raw['members'] as int? ?? 1;
  int get used => raw['connected_channels'] as int? ?? 0;
  int? get channels => _limits['channels'] as int?;
  bool get full => channels != null && used >= channels!;
  bool get hasX => !sold || _limits['x'] == true;
  bool get onTrial => _trial['active'] == true;
  int get trialDays => _trial['days'] as int? ?? 30;
  bool get trialOpen => _trial['available'] == true;

  /// Some days of Team without buying anything. Once plans are on sale, a trial starts with one.
  bool get cardlessTrial => trialOpen && raw['checkout_available'] != true;
  DateTime? get trialEnds => DateTime.tryParse(_trial['ends_at'] as String? ?? '')?.toLocal();
  int get trialDaysLeft =>
      trialEnds == null ? 0 : (trialEnds!.difference(DateTime.now()).inHours / 24).ceil();

  /// Accounts from before the plans went on sale go back to Free when theirs ends.
  bool get backToFree => raw['plan_after'] != 'none';

  Json? get _subscription => raw['subscription'] as Json?;
  bool get subscribed => _subscription != null;

  /// Who collects: `paddle` for the web, `app_store` or `google_play`.
  String? get store => _subscription?['store'] as String?;
  bool get pastDue => _subscription?['status'] == 'past_due';
  DateTime? get renews =>
      DateTime.tryParse(_subscription?['renews_at'] as String? ?? '')?.toLocal();
  DateTime? get ends => DateTime.tryParse(_subscription?['ends_at'] as String? ?? '')?.toLocal();
  bool get yearly => raw['billing_cycle'] == 'yearly';

  Json get _stores => raw['phone_stores'] as Json? ?? const {};

  /// The phone stores that sell plans here.
  List<String> get openStores => (_stores['open'] as List? ?? const []).cast<String>();

  /// Whom a purchase pays for. Only people who can manage the plan get it.
  String? get account => _stores['account'] as String?;

  /// The smaller plan that follows when the paid period ends.
  ({Order order, DateTime at})? get next {
    final next = _stores['next'] as Json?, plan = next?['plan'] as String?;
    if (next == null || !packages.containsKey(plan)) return null;
    return (
      order: Order(plan!, yearly: next['billing_cycle'] == 'yearly'),
      at: DateTime.parse(next['at'] as String).toLocal(),
    );
  }

  /// Channels that post: the connected ones without those the plan locks.
  int get on => used - locked.length;
  Set<String> get locked => {...(raw['locked_account_ids'] as List? ?? const []).cast<String>()};
}

final planProvider = FutureProvider<Plan>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  return Plan(await ref.watch(apiProvider).get('/workspaces/${workspace.id}/plan'));
});

/// How many planned posts each channel has.
final queuedProvider = FutureProvider<Map<String, int>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/posting-schedules/channel-queue-counts', {
    'workspace_id': workspace.id,
  });
  return {
    for (final i in (answer['items'] as List? ?? const []).cast<Json>())
      i['social_account_id'] as String: i['queued'] as int,
  };
});

final pausedProvider = FutureProvider<Set<String>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/posting-schedules/queue-pauses', {
    'workspace_id': workspace.id,
  });
  return {
    for (final i in (answer['items'] as List? ?? const []).cast<Json>())
      i['social_account_id'] as String,
  };
});

/// A post somebody sent for approval.
class Review {
  Review(this.raw) : post = Post.of(raw['snapshot'] as Json);

  final Json raw;
  final Post post;

  String get id => raw['id'] as String;
  String get postId => raw['publication_id'] as String;
  int get epoch => raw['epoch'] as int;
  String get note => raw['note'] as String? ?? '';
  String get from => raw['requested_by_name'] as String? ?? '';
}

final reviewsProvider = FutureProvider.family<List<Review>, String>((ref, workspaceId) async {
  final answer = await ref.watch(apiProvider).get('/publication-reviews', {
    'workspace_id': workspaceId,
  });
  return [
    for (final i in (answer['items'] as List? ?? const []).cast<Json>())
      if (i['current'] == true && i['decision'] == null) Review(i),
  ];
});

/// A network that can be connected here, with what it asks for.
class Network {
  const Network(this.raw);

  final Json raw;

  String get platform => raw['platform'] as String;
  String get way => raw['auth_mode'] as String? ?? 'oauth';
  List<String> get modes =>
      (raw['configured_connection_modes'] as List? ?? const []).cast<String>();
  List<(String, String)> get fields => [
    for (final f in (raw['credential_fields'] as List? ?? const []).cast<Json>())
      (f['key'] as String, f['kind'] as String),
  ];
}

const _bestKnown = [
  'instagram',
  'facebook',
  'tiktok',
  'youtube',
  'linkedin',
  'x',
  'threads',
  'pinterest',
  'bluesky', //
  'mastodon', 'discord', 'telegram', 'slack', 'googlebusiness', 'wordpress', 'tumblr', 'twitch',
];

final networksProvider = FutureProvider<List<Network>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final rows = await ref.watch(apiProvider).list('/accounts/providers', {
    'workspace_id': workspace.id,
  });
  int place(Network n) => switch (_bestKnown.indexOf(n.platform)) {
    -1 => _bestKnown.length,
    final i => i,
  };
  // Mastodon and Pixelfed come once more for every server known here; the person names the server.
  final seen = <Object?>{'devnull'};
  final open = [
    for (final row in rows)
      if (row['configured'] == true && seen.add(row['platform'])) Network(row),
  ];
  // List.sort may swap equals; the place in the answer keeps them in order.
  final order = {for (final (i, n) in open.indexed) n: i};
  return open..sort((a, b) => place(a) != place(b) ? place(a) - place(b) : order[a]! - order[b]!);
});

/// One weekly time of a channel, in the channel's own time zone.
class PostingTime {
  const PostingTime({required this.id, required this.day, required this.minutes});

  final String id;

  /// 0 is Sunday.
  final int day;
  final int minutes;
}

final postingTimesProvider = FutureProvider.family<List<PostingTime>, String>((
  ref,
  channelId,
) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final rows = await ref.watch(apiProvider).list('/posting-schedules', {
    'workspace_id': workspace.id,
    'social_account_id': channelId,
  });
  return [
    for (final r in rows)
      if (r['is_active'] == true && r['social_account_id'] == channelId)
        PostingTime(
          id: r['id'] as String,
          day: r['local_day_of_week'] as int,
          minutes: (r['local_hour'] as int) * 60 + (r['local_minute'] as int),
        ),
  ];
});

class Note {
  const Note(this.raw, this.facts);

  final Json raw, facts;

  String get id => raw['id'] as String;
  String get type => raw['type'] as String? ?? '';
  String get title => raw['title'] as String? ?? '';
  String get body => raw['body'] as String? ?? '';
  bool get unread => raw['read_at'] == null;
  DateTime get at => DateTime.parse(raw['created_at'] as String).toLocal();
  String? get postId => facts['publication_id'] as String?;
  String? get channelId => facts['account_id'] as String?;
  String? get commentId => facts['engagement_id'] as String?;
}

/// An assistant that may use this account, by the token it got when it was connected.
class Assistant {
  const Assistant({required this.id, required this.name, required this.canWrite});

  final String id, name;
  final bool canWrite;
}

final assistantsProvider = FutureProvider<List<Assistant>>((ref) async {
  final rows = await ref.watch(apiProvider).list('/api-tokens');
  return [
    for (final r in rows)
      if (r['status'] == 'active' && (r['scope'] as String).startsWith('mcp:'))
        Assistant(
          id: r['id'] as String,
          name: r['name'] as String,
          canWrite: r['scope'] != 'mcp:read',
        ),
  ];
});

final assistantActsProvider = FutureProvider<List<Json>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  return ref.watch(apiProvider).list('/mcp/activity', {'workspace_id': workspace.id, 'limit': 30});
});

/// The channel as the lists know it, or null while they load.
Channel? channelOf(List<Channel>? all, String id) => all?.where((c) => c.id == id).firstOrNull;
