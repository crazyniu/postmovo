import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../account/account_data.dart';
import '../posts/posts_data.dart';
import 'plans_data.dart';
import 'products.dart';
import 'store_door.dart';

/// The store of this phone, by its own name.
String get storeName => defaultTargetPlatform == TargetPlatform.iOS ? 'App Store' : 'Google Play';

/// The same store in the server's words.
String get storeKey => defaultTargetPlatform == TargetPlatform.iOS ? 'app_store' : 'google_play';

/// How buying or restoring ended.
enum Deal {
  /// The plan runs.
  on,

  /// The smaller plan follows when the paid period ends.
  later,

  /// The server has not confirmed it yet; that goes on by itself.
  confirming,

  /// The store waits for the payment or for a parent.
  pending,
  canceled,

  /// Nothing is on sale here.
  closed,

  /// The store account pays for somebody else's plan.
  elsewhere,

  /// The plan is paid in another store.
  otherStore,

  /// The plan was bought with another account of this store.
  otherAccount,

  /// The purchase was made although another one already pays.
  twice,
  test,
  notAllowed,
  nothing,

  /// This store account had already bought the plan, and it is back.
  found,
  failed,
}

/// What the server's refusal of a purchase means.
Deal dealOf(ApiError e) => switch (e.code) {
  'store_closed' => Deal.closed,
  'store_purchase_pending' => Deal.pending,
  'store_purchase_ended' || 'store_purchase_invalid' => Deal.nothing,
  'store_purchase_elsewhere' => Deal.elsewhere,
  'store_other_subscription' => Deal.twice,
  'store_test_purchase' => Deal.test,
  _ => switch (e.trouble) {
    Trouble.notAllowed => Deal.notAllowed,
    Trouble.offline || Trouble.server || Trouble.signedOut => Deal.confirming,
    _ => Deal.failed,
  },
};

final storeDoorProvider = Provider<StoreDoor>((_) => PhoneStore());

/// What the store sells to this phone. Empty while there is nothing.
final pricesProvider = FutureProvider<Map<String, Price>>((ref) async {
  try {
    return await ref.watch(storeDoorProvider).prices().timeout(const Duration(seconds: 15));
  } on Exception {
    return const {};
  }
}, retry: (_, _) => null);

/// The free days a purchase starts with. Apple gives them to whoever has never had them; at
/// Google they are taken only while the account here still has its trial.
int freeDays(Plan plan, Price? price) =>
    price == null ||
        plan.subscribed ||
        !plan.trialOpen && defaultTargetPlatform != TargetPlatform.iOS
    ? 0
    : price.freeDays;

/// Listens to the store from the start of the app, so that a purchase that was interrupted,
/// waited for a parent or came back after a restart still reaches the server.
final cashierProvider = Provider<Cashier>((ref) {
  final cashier = Cashier(ref);
  ref.onDispose(cashier.close);
  return cashier;
});

class Cashier {
  Cashier(this._ref) {
    _reports = _door.reports.listen(_heard, onError: (_) => _answer(Deal.failed));
    _life = AppLifecycleListener(onResume: catchUp);
    _ref.listen(sessionProvider.select((s) => s.token), (_, token) {
      if (token != null) catchUp();
    }, fireImmediately: true);
  }

  final Ref _ref;
  late final StreamSubscription<Report> _reports;
  late final AppLifecycleListener _life;
  Completer<Deal>? _asked;
  bool _catching = false;

  StoreDoor get _door => _ref.read(storeDoorProvider);

  void close() {
    _reports.cancel();
    _life.dispose();
  }

  void _answer(Deal deal) {
    final asked = _asked;
    _asked = null;
    asked?.complete(deal);
  }

  Future<void> _heard(Report report) async {
    final purchase = report.purchase;
    switch (report.sale) {
      case Sale.pending:
        _answer(Deal.pending);
      case Sale.canceled:
        _answer(Deal.canceled);
      case Sale.failed:
        _answer(Deal.failed);
      case Sale.owned:
        await catchUp();
        _answer(Deal.elsewhere);
      case Sale.bought:
        // Google reports a change that starts later without a purchase.
        _answer(purchase == null ? Deal.on : await _claim(purchase, tries: 3));
        _refresh();
    }
  }

  void _refresh() => _ref
    ..invalidate(planProvider)
    ..invalidate(channelsProvider);

  /// Hands the purchase to the server. The store is told only what the server has settled.
  Future<Deal> _claim(Purchase purchase, {int tries = 1}) async {
    if (_ref.read(sessionProvider).token == null) return Deal.confirming;
    Deal deal;
    try {
      final workspace = await _ref.read(workspaceProvider.future);
      await _ref.read(apiProvider).post('/workspaces/${workspace.id}/plan/store-purchase', {
        'store': storeKey,
        'proof': purchase.proof,
      });
      deal = Deal.on;
    } on ApiError catch (e) {
      deal = dealOf(e);
      if (deal == Deal.confirming && tries > 1) {
        await Future<void>.delayed(const Duration(seconds: 3));
        return _claim(purchase, tries: tries - 1);
      }
      // An ended or foreign purchase is settled as well: the server gave it to whom it belongs.
      if (e.code != 'store_purchase_ended' && deal != Deal.elsewhere) return deal;
    }
    try {
      await _door.finish(purchase);
    } on Exception {
      // The store offers it again at the next start.
    }
    return deal;
  }

  /// Finishes what is still open. Nobody asked for it, so nothing is said.
  Future<void> catchUp() async {
    if (_catching || _ref.read(sessionProvider).token == null) return;
    _catching = true;
    try {
      var changed = false;
      for (final purchase in await _door.unfinished()) {
        changed = await _claim(purchase) == Deal.on || changed;
      }
      if (changed) _refresh();
    } on Exception {
      // The next start of the app tries again.
    } finally {
      _catching = false;
    }
  }

  Future<Plan> _plan() {
    _ref.invalidate(planProvider);
    return _ref.read(planProvider.future);
  }

  /// What this store account has bought, handed to the server. [on] is the purchase that pays
  /// for this plan.
  Future<(Deal, Purchase?)> _reclaim() async {
    final List<Purchase> owned;
    try {
      owned = await _door.owned();
    } on Exception {
      return (Deal.failed, null);
    }
    var worst = Deal.nothing;
    for (final purchase in owned) {
      final deal = await _claim(purchase);
      if (deal == Deal.on) return (Deal.on, purchase);
      if (deal != Deal.nothing) worst = deal;
    }
    return (worst, null);
  }

  /// Buys [order], or changes the plan to it.
  Future<Deal> buy(Order order) async {
    final Plan plan;
    try {
      // Asked afresh: somebody may have bought on the web in the meantime.
      plan = await _plan();
    } on ApiError catch (e) {
      return e.trouble == Trouble.notAllowed ? Deal.notAllowed : Deal.failed;
    }
    final account = plan.account;
    if (!plan.canManage) return Deal.notAllowed;
    if (plan.subscribed && plan.store != storeKey) return Deal.otherStore;
    if (account == null || !plan.openStores.contains(storeKey)) return Deal.closed;
    if ((await _ref.read(pricesProvider.future))[order.id] == null) {
      _ref.invalidate(pricesProvider);
      return Deal.closed;
    }
    // A store account holds one subscription. One that pays for somebody else must not be
    // changed from here.
    final (had, old) = await _reclaim();
    if (had == Deal.on && !plan.subscribed) {
      _refresh();
      return Deal.found;
    }
    if (had != Deal.on && had != Deal.nothing) return had;
    if (had == Deal.nothing && plan.subscribed) return Deal.otherAccount;

    final current = plan.order, now = current == null || order.outranks(current);
    final asked = _asked = Completer<Deal>();
    final Sale? trouble;
    try {
      trouble = await _door.open(
        order,
        account: account,
        instead: old,
        now: now,
        trial: !plan.subscribed && plan.trialOpen,
        trialing: plan.subscribed && plan.onTrial,
      );
    } on Exception {
      _asked = null;
      return Deal.failed;
    }
    if (trouble != null) {
      if (trouble == Sale.owned) await catchUp();
      _asked = null;
      return trouble == Sale.owned ? Deal.confirming : Deal.failed;
    }
    final deal = await asked.future;
    if (deal != Deal.on) return deal;
    try {
      final after = await _plan();
      return after.next == null ? Deal.on : Deal.later;
    } on ApiError {
      return Deal.on;
    }
  }

  /// Asks the store for what this person bought before, on this phone or another.
  Future<Deal> restore() async {
    final (deal, _) = await _reclaim();
    final plan = await _plan();
    _ref.invalidate(channelsProvider);
    return plan.subscribed ? Deal.found : deal;
  }
}
