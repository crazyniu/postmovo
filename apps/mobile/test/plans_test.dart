import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/features/account/account_data.dart';
import 'package:postmovo/features/plans/plans_data.dart';

void main() {
  test('the app sells what the server sells', () {
    final server = jsonDecode(
      File('../server/internal/services/postmovoplans/packages.json').readAsStringSync(),
    ) as Json;
    expect(
      [for (final MapEntry(:key, :value) in packages.entries) (key, value)],
      [
        for (final MapEntry(:key, :value) in (server['packages'] as Json).entries)
          if (value case {
            'monthly': final int monthly,
            'channels': final int channels,
            'x_posts': final int xPosts,
          })
            (key, (monthly: monthly, channels: channels, xPosts: xPosts)),
      ],
    );
    expect(const Order('team', yearly: true).price, 39 * (server['yearly_months'] as int));
  });

  test('a year costs ten months', () {
    expect((const Order('agency').price, const Order('agency', yearly: true).price), (99, 990));
    expect(const Order('team').saved, 78);
    expect(usd(1200), r'$1,200');
  });

  test('the smallest plan that holds the channels and the people', () {
    expect(
      [
        for (final n in const [0, 5, 6, 15, 16, 100, 101]) fitting(n).plan,
      ],
      ['essentials', 'essentials', 'team', 'team', 'agency', 'agency', 'agency'],
    );
    expect(fitting(2, people: 3).plan, 'team');
    expect(const Order('team').above, const Order('agency'));
    expect(const Order('agency').above, isNull);
  });

  test('a free workspace over its limit has locked channels and room for a trial', () {
    Plan free({required bool onSale}) => Plan({
      'enabled': true,
      'plan': 'free',
      'plan_after': 'free',
      'connected_channels': 4,
      'locked_account_ids': const ['a'],
      'limits': const {'channels': 3, 'x': false},
      'trial': const {'available': true, 'active': false, 'days': 30},
      'can_manage': true,
      'checkout_available': onSale,
    });
    final plan = free(onSale: false);
    expect(
      (plan.free, plan.full, plan.hasX, plan.trialOpen, plan.on),
      (true, true, false, true, 3),
    );
    expect(plan.order, isNull);
    expect(
      (plan.cardlessTrial, free(onSale: true).cardlessTrial),
      (true, false),
      reason: 'a trial starts with a plan once plans are on sale',
    );
  });

  test('no plan, a paid one and a given one', () {
    const none = Plan({'enabled': true, 'plan': 'none', 'plan_after': 'none'});
    expect((none.none, none.free, none.given, none.backToFree), (true, false, false, false));
    const paid = Plan({
      'enabled': true,
      'plan': 'team',
      'billing_cycle': 'yearly',
      'subscription': {'store': 'paddle', 'status': 'past_due'},
    });
    expect((paid.subscribed, paid.store, paid.pastDue, paid.given), (true, 'paddle', true, false));
    expect(paid.order, const Order('team', yearly: true));
    const given = Plan({'enabled': true, 'plan': 'agency'});
    expect((given.given, given.order), (true, null));
  });
}
