import 'dart:math' as math;

import 'plans_data.dart';

/// Names registered at Apple and Google. They can never be changed there. The server has the
/// same ones in postmovostores/products.go.
///
/// The one Google Play subscription; each product is a base plan of it.
const playSubscription = 'postmovo';

extension Product on Order {
  /// The product's name in both stores, such as `team3yearly`. Apple refuses hyphens and Google
  /// anything but hyphens, so it has only letters and digits.
  String get id => '$plan$channels${yearly ? 'yearly' : 'monthly'}';

  /// Changing from [other] to this one is an upgrade and starts at once. Any other change
  /// waits for the end of the paid period. The server ranks them the same way.
  bool outranks(Order other) {
    final mine = copyWith(yearly: false).price, theirs = other.copyWith(yearly: false).price;
    if (mine != theirs) return mine > theirs;
    if (plan != other.plan) return plan == 'team';
    return yearly && !other.yearly;
  }
}

/// Every product the stores sell.
final allProducts = [
  for (final plan in const ['essentials', 'team'])
    for (final yearly in const [false, true])
      for (var channels = 1; channels <= mostChannels; channels++)
        if (Order(plan, channels, yearly: yearly).sold) Order(plan, channels, yearly: yearly),
];

/// The largest channel count sold for this plan and cycle. Google Play's highest price differs
/// from country to country, so the dearest yearly plans are missing in some of them.
int mostSold(Order order, Iterable<String> here) {
  final counts = [
    for (final o in here.map(orderOf).nonNulls)
      if (o.plan == order.plan && o.yearly == order.yearly) o.channels,
  ];
  return counts.isEmpty ? order.most : counts.reduce(math.max);
}

/// The order behind a product ID, or null for a name the stores do not sell.
Order? orderOf(String id) => allProducts.where((o) => o.id == id).firstOrNull;
