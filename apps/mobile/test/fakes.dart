import 'dart:async';

import 'package:postmovo/core/api.dart';
import 'package:postmovo/core/session.dart';
import 'package:postmovo/features/plans/plans_data.dart';
import 'package:postmovo/features/plans/products.dart';
import 'package:postmovo/features/plans/store_door.dart';

/// What buying a plan touches: somebody signed in, the server and the store of the phone.
class SignedIn extends SessionNotifier {
  @override
  Session build() => const Session(SessionState.signedIn, token: 'token');
}

/// The server: a plan, the channels, and an answer for each purchase handed in.
class FakeServer extends Api {
  FakeServer() : super(token: 'token', onSignedOut: () {});

  Json plan = {
    'enabled': true,
    'plan': 'free',
    'can_manage': true,
    'phone_stores': {
      'open': ['google_play', 'app_store'],
      'account': 'org-1',
    },
  };
  List<String> networks = [];
  final answers = <String, ApiError>{};
  final claimed = <String>[];
  void Function(String proof)? onClaim;

  /// [trial] is the free time the subscription starts with.
  void runs(String plan, {String store = 'google_play', bool trial = false, Json? next}) =>
      this.plan = {
        ...this.plan,
        'plan': plan,
        'billing_cycle': 'monthly',
        'subscription': {'store': store, 'status': trial ? 'trialing' : 'active'},
        'trial': {
          'active': trial,
          'available': false,
          'days': 14,
          if (trial) 'ends_at': DateTime.now().add(const Duration(days: 14)).toIso8601String(),
        },
        'phone_stores': {...this.plan['phone_stores'] as Json, 'next': ?next},
      };

  @override
  Future<Json> get(String path, [Json? query]) async => plan;

  @override
  Future<List<Json>> list(String path, [Json? query]) async => [
    for (final network in networks)
      {'id': network, 'platform': network, 'account_username': 'studio'},
  ];

  @override
  Future<Json> post(String path, [Object? body, Json? query]) async {
    final proof = (body! as Json)['proof'] as String;
    claimed.add(proof);
    if (answers[proof] case final refusal?) throw refusal;
    onClaim?.call(proof);
    return plan;
  }
}

class FakeDoor implements StoreDoor {
  final _reports = StreamController<Report>.broadcast();
  List<Purchase> has = [], open_ = [];
  Map<String, Price> sells = {
    for (final o in allProducts) o.id: Price(usd(o.price), o.price.toDouble(), 'USD', freeDays: 14),
  };
  final finished = <String>[];
  Report result = const Report(Sale.bought, Purchase('new'));
  ({Order order, String account, String? instead, bool now, bool trial, bool trialing})? asked;

  void tell(Report report) => _reports.add(report);

  @override
  Stream<Report> get reports => _reports.stream;
  @override
  Future<Map<String, Price>> prices() async => sells;
  @override
  Future<List<Purchase>> owned() async => has;
  @override
  Future<List<Purchase>> unfinished() async => open_;
  @override
  Future<Sale?> open(
    Order order, {
    required String account,
    Purchase? instead,
    bool now = true,
    bool trial = false,
    bool trialing = false,
  }) async {
    asked = (
      order: order,
      account: account,
      instead: instead?.proof,
      now: now,
      trial: trial,
      trialing: trialing,
    );
    Timer.run(() => tell(result));
    return null;
  }

  @override
  Future<void> finish(Purchase purchase) async => finished.add(purchase.proof);
}
