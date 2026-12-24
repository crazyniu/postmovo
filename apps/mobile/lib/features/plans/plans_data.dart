import 'package:intl/intl.dart';

import '../account/account_data.dart';

/// The plans on sale, from small to large: US dollars a month, channels, and posts a month on X.
/// The same numbers stand in the server's packages.json.
const packages = {
  'essentials': (monthly: 19, channels: 5, xPosts: 100),
  'team': (monthly: 39, channels: 15, xPosts: 300),
  'agency': (monthly: 99, channels: 100, xPosts: 1000),
};

/// What Free holds, for accounts that go back to it.
const freeChannels = 3;

/// A year costs ten months.
const _yearlyMonths = 10;

/// A plan by the month or the year.
class Order {
  const Order(this.plan, {this.yearly = false});

  final String plan;
  final bool yearly;

  String get name => planName(plan);
  int get channels => packages[plan]!.channels;
  int get xPosts => packages[plan]!.xPosts;
  int get monthly => packages[plan]!.monthly;
  int get price => monthly * (yearly ? _yearlyMonths : 1);

  /// What a year costs less than twelve months.
  int get saved => monthly * (12 - _yearlyMonths);

  /// Room for other people, with approvals and several workspaces.
  bool get forTeams => plan != 'essentials';

  /// The next larger plan.
  Order? get above {
    final all = packages.keys.toList(), next = all.indexOf(plan) + 1;
    return next < all.length ? copyWith(plan: all[next]) : null;
  }

  Order copyWith({String? plan, bool? yearly}) =>
      Order(plan ?? this.plan, yearly: yearly ?? this.yearly);

  @override
  bool operator ==(Object other) => other is Order && other.plan == plan && other.yearly == yearly;

  @override
  int get hashCode => Object.hash(plan, yearly);
}

/// The smallest plan that holds the channels and the people.
Order fitting(int channels, {int people = 1}) => packages.keys
    .map(Order.new)
    .firstWhere(
      (o) => o.channels >= channels && (people <= 1 || o.forTeams),
      orElse: () => Order(packages.keys.last),
    );

/// Prices are in US dollars everywhere.
String usd(int amount) => '\$${count(amount)}';

String count(int n) => NumberFormat('#,##0', 'en').format(n);

/// The plans keep their names in every language.
String planName(String plan) => switch (plan) {
  'essentials' => 'Essentials',
  'team' => 'Team',
  'agency' => 'Agency',
  _ => 'Free',
};

extension Bought on Plan {
  /// What is paid for now, or after the free trial it started with.
  Order? get order => subscribed && packages.containsKey(name) ? Order(name, yearly: yearly) : null;

  /// Has room for other people already, in a trial as well.
  bool get forTeams => packages.containsKey(name) && Order(name).forTeams;
}
