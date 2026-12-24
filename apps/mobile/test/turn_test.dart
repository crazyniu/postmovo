import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/models/post.dart';

/// One channel goes out by itself, one waits for the person.
Post post(Duration fromNow, {Duration? later, String status = 'scheduled'}) {
  final at = DateTime.now().add(fromNow);
  String iso(DateTime d) => d.toUtc().toIso8601String();
  return Post.of({
    'id': 'post-1',
    'workspace_id': 'space-1',
    'status': 'scheduled',
    'scheduled_at': iso(at),
    'segments': const <Map<String, dynamic>>[],
    'renditions': [
      {
        'id': 'r-1',
        'social_account_id': 'bluesky-1',
        'platform': 'bluesky',
        'status': 'scheduled',
        'delivery_mode': 'automatic',
      },
      {
        'id': 'r-2',
        'social_account_id': 'instagram-1',
        'platform': 'instagram',
        'status': status,
        'delivery_mode': 'reminder',
        if (later != null) 'remind_at': iso(at.add(later)),
      },
    ],
  });
}

void main() {
  test('a post is the person’s turn only once its time has come', () {
    expect(post(const Duration(hours: 1)).due, isNull);
    expect(post(const Duration(minutes: -5)).due?.channelId, 'instagram-1');
    expect(post(const Duration(minutes: -5), status: 'published').due, isNull);
  });

  test('a later reminder counts until the post is moved behind it', () {
    final later = post(const Duration(minutes: -5), later: const Duration(minutes: 30));
    expect(later.timeOf(later.turns.single)!.isAfter(DateTime.now()), isTrue);
    final moved = post(const Duration(hours: 1), later: const Duration(hours: -2));
    expect(moved.timeOf(moved.turns.single), moved.plannedAt);
  });
}
