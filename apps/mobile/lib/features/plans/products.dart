import 'plans_data.dart';

/// Names registered at Apple and Google. They can never be changed there. The server has the
/// same ones in postmovostores/products.go.
///
/// The one Google Play subscription; each product is a base plan of it.
const playSubscription = 'postmovo';

extension Product on Order {
  /// The product's name in both stores, such as `team-3-yearly`.
  String get id => '$plan-$channels-${yearly ? 'yearly' : 'monthly'}';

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
        Order(plan, channels, yearly: yearly),
];

/// The order behind a product ID, or null for a name the stores do not sell.
Order? orderOf(String id) => allProducts.where((o) => o.id == id).firstOrNull;
