import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/features/account/account_data.dart';
import 'package:postmovo/features/plans/plans_data.dart';

void main() {
  test('a price is channels times the rate, and ten months for a year', () {
    expect(const Order('essentials', 4).price, 24);
    expect(const Order('essentials', 4, yearly: true).price, 240);
    expect(const Order('team', 10, yearly: true).price, 1200);
    expect(usd(1200), r'$1,200');
  });

  test('a free workspace over its limit has locked channels and room for a trial', () {
    const plan = Plan({
      'enabled': true,
      'plan': 'free',
      'connected_channels': 4,
      'locked_account_ids': ['a'],
      'limits': {'channels': 3, 'x': false},
      'trial': {'available': true, 'active': false, 'days': 14},
      'can_manage': true,
    });
    expect(
      (plan.free, plan.full, plan.hasX, plan.trialOpen, plan.on),
      (true, true, false, true, 3),
    );
    expect(plan.order, isNull);
  });

  test('a paid plan says what was bought and where', () {
    Plan paid(int channels) => Plan({
      'enabled': true,
      'plan': 'team',
      'paid_channels': channels,
      'billing_cycle': 'yearly',
      'subscription': {'store': 'paddle', 'status': 'past_due'},
    });
    final plan = paid(3);
    expect((plan.subscribed, plan.store, plan.pastDue), (true, 'paddle', true));
    expect(plan.order?.price, 360);
    // Above ten channels the web has other rates; the app shows no price then.
    expect(paid(12).order, isNull);
  });
}
