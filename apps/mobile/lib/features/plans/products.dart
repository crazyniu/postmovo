import 'plans_data.dart';

/// Names registered at Apple and Google. They can never be changed there. The server has the
/// same ones in postmovostores/products.go.
///
/// The one Google Play subscription; each product is a base plan of it.
const playSubscription = 'postmovo';

extension Product on Order {
  /// The product's name in both stores, such as `teamyearly`. Apple refuses hyphens and Google
  /// anything but hyphens, so it has only letters.
  String get id => '$plan${yearly ? 'yearly' : 'monthly'}';

  /// Changing from [other] to this one is an upgrade and starts at once. Any other change
  /// waits for the end of the paid period. The server ranks them the same way.
  bool outranks(Order other) =>
      monthly == other.monthly ? yearly && !other.yearly : monthly > other.monthly;
}

/// Every product the stores sell. Google Play's highest price differs from country to country,
/// so the dearest ones are missing in some of them.
final allProducts = [
  for (final plan in packages.keys)
    for (final yearly in const [false, true]) Order(plan, yearly: yearly),
];

/// The order behind a product ID, or null for a name the stores do not sell.
Order? orderOf(String id) => allProducts.where((o) => o.id == id).firstOrNull;
