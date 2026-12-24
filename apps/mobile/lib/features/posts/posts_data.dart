import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../models/post.dart';

final channelsProvider = FutureProvider<List<Channel>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final rows = await ref.watch(apiProvider).list('/accounts', {'workspace_id': workspace.id});
  return rows.map(Channel.of).toList();
});

/// The channels the calendar is narrowed to. Empty means all.
class ChannelFilter extends Notifier<Set<String>> {
  @override
  Set<String> build() {
    ref.watch(sessionProvider.select((s) => s.workspaceId));
    return const {};
  }

  void set(Set<String> ids) => state = ids;
}

final channelFilterProvider = NotifierProvider<ChannelFilter, Set<String>>(ChannelFilter.new);

/// The posts of a month and the weeks at its edges. Kept while the app runs, read again on change.
final _monthPosts = FutureProvider.family<List<Post>, DateTime>((ref, month) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final rows = await ref.watch(apiProvider).list('/publications', {
    'workspace_id': workspace.id,
    'calendar_from': month.plusDays(-7).iso,
    'calendar_before': month.plusMonths(1).plusDays(14).iso,
    'limit': 200,
  });
  return rows.map(Post.of).where((p) => p.at != null).toList()
    ..sort((a, b) => a.at!.compareTo(b.at!));
});

final monthPostsProvider = Provider.family<AsyncValue<List<Post>>, DateTime>((ref, month) {
  final only = ref.watch(channelFilterProvider);
  return ref
      .watch(_monthPosts(month))
      .whenData(
        (all) => only.isEmpty
            ? all
            : all.where((p) => p.outlets.any((o) => only.contains(o.channelId))).toList(),
      );
});

/// All planned posts from now on, as far as this month's answer reaches: at least two weeks.
final comingPostsProvider = FutureProvider<List<Post>>((ref) async {
  final all = await ref.watch(_monthPosts(DateTime.now().month1).future);
  return all.where((p) => p.state == PostState.planned).toList();
});

final monthSlotsProvider = FutureProvider.family<List<Slot>, DateTime>((ref, month) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final now = DateTime.now(), end = month.plusMonths(1).plusDays(14);
  final start = month.plusDays(-7).isBefore(now) ? now : month.plusDays(-7);
  if (!end.isAfter(now)) return const [];
  final answer = await ref.watch(apiProvider).get('/posting-schedules/channel-free-slots', {
    'workspace_id': workspace.id,
    'from': start.iso,
    'to': end.iso,
  });
  final byTime = <DateTime, List<String>>{};
  for (final row in (answer['items'] as List? ?? const []).cast<Json>()) {
    final at = DateTime.parse(row['at'] as String).toLocal();
    (byTime[at] ??= []).add(row['social_account_id'] as String);
  }
  return [for (final e in byTime.entries) Slot(e.key, e.value)]
    ..sort((a, b) => a.at.compareTo(b.at));
});

/// Posts that did not arrive and still wait for a decision, newest first.
final failedPostsProvider = FutureProvider<List<Post>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final rows = await ref.watch(apiProvider).list('/publications', {
    'workspace_id': workspace.id,
    'activity_bucket': 'failed',
    'limit': 20,
  });
  return rows.map(Post.of).where((p) => !p.dismissed && p.state != PostState.sending).toList();
});

/// Unfinished posts without a time, newest first.
final draftsProvider = FutureProvider<List<Post>>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final rows = await ref.watch(apiProvider).list('/publications', {
    'workspace_id': workspace.id,
    'status': 'draft',
    'limit': 100,
  });
  return rows.map(Post.of).where((p) => p.state == PostState.draft).toList()
    ..sort((a, b) => b.updatedAt.compareTo(a.updatedAt));
});

final unreadProvider = FutureProvider<int>((ref) async {
  final workspace = await ref.watch(workspaceProvider.future);
  final answer = await ref.watch(apiProvider).get('/notifications', {
    'workspace_id': workspace.id,
    'limit': 1,
  });
  return answer['unread_count'] as int? ?? 0;
});

/// After any change to a post.
void postsChanged(dynamic ref) {
  ref
    ..invalidate(_monthPosts)
    ..invalidate(monthSlotsProvider)
    ..invalidate(failedPostsProvider)
    ..invalidate(draftsProvider);
}
