import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/features/posts/post_numbers.dart';

ChannelNumbers report(
  Json metrics, {
  String status = 'ok',
  String? code,
  String? collected = '2026-12-20T10:00:00Z',
  Json? visibility,
}) => ChannelNumbers.of({
  'metrics': metrics,
  'status': status,
  'error_code': ?code,
  'collected_at': ?collected,
  'visibility': ?visibility,
});

void main() {
  test('views, impressions and reach count as seen, averages are left out', () {
    final all = PostNumbers({
      'youtube': report({'views': 1200, 'likes': 40, 'average_view_duration': 31000}),
      'x': report({'impressions': 300, 'likes': 5, 'reposts': 2, 'quotes': 1}),
      'instagram': report({'reach': 90, 'reactions': 7, 'shares': 3}),
    });
    expect(all.totals, {'seen': 1590, 'likes': 52, 'shares': 6});
    expect(all.byImpressions, isFalse);
  });

  test('a post seen only on networks that count impressions says so', () {
    final all = PostNumbers({
      'linkedin': report(
        {'impressions': 10, 'reach': 8},
        visibility: {'metric': 'impressions', 'value': 10},
      ),
      'bluesky': report({'likes': 2}),
    });
    expect(all.byImpressions, isTrue);
    expect(all.totals['seen'], 10);
  });

  test('a channel without numbers says why', () {
    Missing? why(String status, {String? code, String? collected}) =>
        report(const {}, status: status, code: code, collected: collected).missing;
    expect(why('pending'), Missing.first);
    expect(why('pending', code: 'post_not_public'), Missing.notPublic);
    expect(why('ok'), Missing.quiet);
    expect(why('permission_required'), Missing.signIn);
    expect(why('permission_required', code: 'feature_disabled'), Missing.never);
    expect(why('unsupported'), Missing.never);
    expect(why('failed'), Missing.later);
    expect(why('not_found'), Missing.quiet);
    expect(why('not_found', collected: '2026-12-20T10:00:00Z'), Missing.gone);
    // The last numbers stay when only the newest try failed.
    expect(report({'views': 5}, status: 'failed').missing, isNull);
  });
}
