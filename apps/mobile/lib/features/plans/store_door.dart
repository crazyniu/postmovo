// The two store packages come with in_app_purchase, which hides what differs between them.
// ignore_for_file: depend_on_referenced_packages
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:in_app_purchase/in_app_purchase.dart';
import 'package:in_app_purchase_android/billing_client_wrappers.dart';
import 'package:in_app_purchase_android/in_app_purchase_android.dart';
import 'package:in_app_purchase_storekit/store_kit_2_wrappers.dart';

import 'plans_data.dart';
import 'products.dart';

enum Sale { bought, pending, canceled, owned, failed }

/// Something this store account bought. The server asks the store what it is worth.
class Purchase {
  const Purchase(this.proof, {this.done = false, this.raw});

  /// Apple's signed transaction or Google's purchase token.
  final String proof;

  /// The store already knows that it was delivered.
  final bool done;
  final Object? raw;
}

/// What the store reports about a sale. Without a [purchase] there is nothing to hand in.
class Report {
  const Report(this.sale, [this.purchase]);

  final Sale sale;
  final Purchase? purchase;
}

/// A price as the store shows it.
class Price {
  const Price(this.text, this.amount, this.currency);

  final String text, currency;
  final double amount;
}

/// The store of the phone. Tests put another one in its place.
abstract class StoreDoor {
  Stream<Report> get reports;

  /// The products on sale by their ID; empty while there are none or the store is out of reach.
  Future<Map<String, Price>> prices();

  /// What this store account has bought and still runs.
  Future<List<Purchase>> owned();

  /// Purchases the store waits to have confirmed.
  Future<List<Purchase>> unfinished();

  /// Opens the store's own sheet. The result comes through [reports]. Null when it opened.
  Future<Sale?> open(Order order, {required String account, Purchase? instead, bool now = true});

  Future<void> finish(Purchase purchase);
}

/// The words of both stores in the few this app tells apart.
Sale saleOf(PurchaseStatus status, String? error) => switch (status) {
  PurchaseStatus.purchased || PurchaseStatus.restored => Sale.bought,
  PurchaseStatus.pending => Sale.pending,
  PurchaseStatus.canceled => Sale.canceled,
  PurchaseStatus.error when error == 'BillingResponse.itemAlreadyOwned' => Sale.owned,
  PurchaseStatus.error => Sale.failed,
};

Report reportOf(PurchaseDetails details) {
  final proof = details.verificationData.serverVerificationData;
  return Report(
    saleOf(details.status, details.error?.message),
    proof.isEmpty ? null : Purchase(proof, done: !details.pendingCompletePurchase, raw: details),
  );
}

class PhoneStore implements StoreDoor {
  final _shop = InAppPurchase.instance;
  final _products = <String, ProductDetails>{};

  bool get _apple => defaultTargetPlatform == TargetPlatform.iOS;

  @override
  Stream<Report> get reports => _shop.purchaseStream.expand((all) => all.map(reportOf));

  @override
  Future<Map<String, Price>> prices() async {
    if (!await _shop.isAvailable()) return const {};
    final answer = await _shop.queryProductDetails(
      _apple ? {for (final o in allProducts) o.id} : {playSubscription},
    );
    _products.clear();
    for (final product in answer.productDetails) {
      if (product is GooglePlayProductDetails) {
        final i = product.subscriptionIndex,
            offers = product.productDetails.subscriptionOfferDetails;
        // Offers are discounts of a base plan; the base plan itself has no offer ID.
        if (i == null || offers == null || offers[i].offerId != null) continue;
        _products[offers[i].basePlanId] = product;
      } else {
        _products[product.id] = product;
      }
    }
    _products.removeWhere((id, _) => orderOf(id) == null);
    return {
      for (final MapEntry(:key, :value) in _products.entries)
        key: Price(value.price, value.rawPrice, value.currencyCode),
    };
  }

  @override
  Future<List<Purchase>> owned() async =>
      _apple ? _signed(await SK2Transaction.currentEntitlements()) : _past();

  @override
  Future<List<Purchase>> unfinished() async => _apple
      ? _signed(await SK2Transaction.unfinishedTransactions())
      : [...(await _past()).where((p) => !p.done)];

  List<Purchase> _signed(List<SK2Transaction> all) => [
    for (final t in all)
      if (t.receiptData case final proof? when proof.isNotEmpty) Purchase(proof, raw: t),
  ];

  Future<List<Purchase>> _past() async {
    final answer = await _shop
        .getPlatformAddition<InAppPurchaseAndroidPlatformAddition>()
        .queryPastPurchases();
    if (answer.error case final error?) throw PlatformException(code: error.code);
    return [
      for (final p in answer.pastPurchases)
        if (p.productID == playSubscription && p.status != PurchaseStatus.pending)
          Purchase(
            p.verificationData.serverVerificationData,
            done: p.billingClientPurchase.isAcknowledged,
            raw: p,
          ),
    ];
  }

  @override
  Future<Sale?> open(
    Order order, {
    required String account,
    Purchase? instead,
    bool now = true,
  }) async {
    final product = _products[order.id], old = instead?.raw;
    if (product == null) return Sale.failed;
    try {
      final opened = await _shop.buyNonConsumable(
        purchaseParam: product is GooglePlayProductDetails
            ? GooglePlayPurchaseParam(
                productDetails: product,
                applicationUserName: account,
                offerToken: product.offerToken,
                changeSubscriptionParam: old is GooglePlayPurchaseDetails
                    ? ChangeSubscriptionParam(
                        oldPurchaseDetails: old,
                        // Within one subscription Google takes only these two.
                        replacementMode: now
                            ? ReplacementMode.chargeFullPrice
                            : ReplacementMode.withoutProration,
                      )
                    : null,
              )
            : PurchaseParam(productDetails: product, applicationUserName: account),
      );
      return opened ? null : Sale.failed;
    } on PlatformException catch (e) {
      return e.code == 'storekit_duplicate_product_object' ? Sale.owned : Sale.failed;
    }
  }

  @override
  Future<void> finish(Purchase purchase) async {
    switch (purchase.raw) {
      case final PurchaseDetails details when details.pendingCompletePurchase:
        await _shop.completePurchase(details);
      case final SK2Transaction transaction:
        await SK2Transaction.finish(int.parse(transaction.id));
    }
  }
}
