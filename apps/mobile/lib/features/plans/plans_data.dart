import 'dart:math' as math;

import 'package:intl/intl.dart';

import '../account/account_data.dart';

/// The phone sells plans for up to ten channels; each count is a product of its own in the stores.
const mostChannels = 10;

/// What a channel costs a month in US dollars, up to [mostChannels] of them. The same
/// numbers stand in the server's rates.json.
const _monthly = {'essentials': 6, 'team': 12};

/// The App Store's highest price in US dollars. Team by the year reaches it above eight channels.
const _highestPrice = 1000;

/// A yearly plan costs ten months.
const _yearlyMonths = 10;

class Order {
  const Order(this.plan, this.channels, {this.yearly = false});

  final String plan;
  final int channels;
  final bool yearly;

  String get name => planName(plan);
  int get each => _monthly[plan]! * (yearly ? _yearlyMonths : 1);
  int get price => each * channels;

  /// The phone stores sell it.
  bool get sold => channels >= 1 && channels <= mostChannels && price <= _highestPrice;

  /// The most channels the stores sell of this plan, by the month or the year.
  int get most => math.min(mostChannels, _highestPrice ~/ each);

  Order copyWith({String? plan, int? channels, bool? yearly}) =>
      Order(plan ?? this.plan, channels ?? this.channels, yearly: yearly ?? this.yearly);
}

/// Prices are in US dollars everywhere.
String usd(int amount) => '\$${NumberFormat('#,##0', 'en').format(amount)}';

/// The plans keep their names in every language.
String planName(String plan) => plan == 'team' ? 'Team' : 'Essentials';

extension Bought on Plan {
  /// What is paid for now. The rates above ten channels are the web's; nothing is guessed for them.
  Order? get order =>
      subscribed && paid >= 1 && paid <= mostChannels ? Order(name, paid, yearly: yearly) : null;
}
