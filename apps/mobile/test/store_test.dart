import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:in_app_purchase/in_app_purchase.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/core/session.dart';
import 'package:postmovo/features/plans/plans_data.dart';
import 'package:postmovo/features/plans/products.dart';
import 'package:postmovo/features/plans/store.dart';
import 'package:postmovo/features/plans/store_door.dart';
import 'package:postmovo/models/people.dart';

class _SignedIn extends SessionNotifier {
  @override
  Session build() => const Session(SessionState.signedIn, token: 'token');
}

/// The server: a plan, and an answer for each purchase handed in.
class _Server extends Api {
  _Server() : super(token: 'token', onSignedOut: () {});

  Json plan = {
    'enabled': true,
    'plan': 'free',
    'can_manage': true,
    'phone_stores': {
      'open': ['google_play', 'app_store'],
      'account': 'org-1',
    },
  };
  final answers = <String, ApiError>{};
  final claimed = <String>[];
  void Function(String proof)? onClaim;

  void runs(String plan, int channels, {String store = 'google_play', Json? next}) => this.plan = {
    ...this.plan,
    'plan': plan,
    'paid_channels': channels,
    'billing_cycle': 'monthly',
    'subscription': {'store': store, 'status': 'active'},
    'phone_stores': {...this.plan['phone_stores'] as Json, 'next': ?next},
  };

  @override
  Future<Json> get(String path, [Json? query]) async => plan;

  @override
  Future<Json> post(String path, [Object? body, Json? query]) async {
    final proof = (body! as Json)['proof'] as String;
    claimed.add(proof);
    if (answers[proof] case final refusal?) throw refusal;
    onClaim?.call(proof);
    return plan;
  }
}

class _Door implements StoreDoor {
  final _reports = StreamController<Report>.broadcast();
  List<Purchase> has = [], open_ = [];
  Map<String, Price> sells = {for (final o in allProducts) o.id: const Price(r'$6.00', 6, 'USD')};
  final finished = <String>[];
  Report result = const Report(Sale.bought, Purchase('new'));
  ({Order order, String account, String? instead, bool now})? asked;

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
  }) async {
    asked = (order: order, account: account, instead: instead?.proof, now: now);
    Timer.run(() => tell(result));
    return null;
  }

  @override
  Future<void> finish(Purchase purchase) async => finished.add(purchase.proof);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  late _Server server;
  late _Door door;

  Cashier open() {
    final box = ProviderContainer(
      overrides: [
        sessionProvider.overrideWith(_SignedIn.new),
        apiProvider.overrideWithValue(server),
        storeDoorProvider.overrideWithValue(door),
        workspaceProvider.overrideWith((_) async => Workspace.of({'id': 'ws-1', 'name': 'Studio'})),
      ],
    );
    addTearDown(box.dispose);
    return box.read(cashierProvider);
  }

  setUp(() {
    server = _Server();
    door = _Door();
  });

  test('thirty-eight products, each with the name the server knows', () {
    expect({for (final o in allProducts) o.id}, hasLength(38));
    expect(const Order('team', 3, yearly: true).id, 'team3yearly');
    for (final order in allProducts) {
      final read = orderOf(order.id)!;
      expect((read.plan, read.channels, read.yearly), (order.plan, order.channels, order.yearly));
    }
    expect(orderOf('team11yearly'), isNull);
    expect(orderOf('team9yearly'), isNull, reason: 'above the highest price of the App Store');
    expect(const Order('team', 9, yearly: true).most, 8);
    expect(orderOf('postmovo'), isNull);
  });

  test('a country without the dearest yearly plans stops at the ones it has', () {
    const yearly = Order('team', 1, yearly: true);
    expect(mostSold(yearly, const []), 8);
    expect(mostSold(yearly, allProducts.map((o) => o.id)), 8);
    expect(mostSold(yearly, const ['team6yearly', 'team7yearly', 'team10monthly']), 7);
    expect(mostSold(yearly.copyWith(yearly: false), const ['team7yearly', 'team10monthly']), 10);
  });

  test('only a larger plan starts at once', () {
    const team2 = Order('team', 2), essentials4 = Order('essentials', 4);
    expect(const Order('essentials', 5).outranks(team2), isTrue);
    expect(team2.outranks(essentials4), isTrue, reason: 'the same price, but Team');
    expect(essentials4.outranks(team2), isFalse);
    expect(team2.copyWith(yearly: true).outranks(team2), isTrue);
    expect(team2.outranks(team2.copyWith(yearly: true)), isFalse);
    expect(team2.outranks(team2), isFalse);
  });

  test('the words of the stores', () {
    PurchaseDetails details(PurchaseStatus status, {String proof = 'p', String? error}) =>
        PurchaseDetails(
            productID: '',
            verificationData: PurchaseVerificationData(
              localVerificationData: '',
              serverVerificationData: proof,
              source: 'google_play',
            ),
            transactionDate: null,
            status: status,
          )
          ..error = error == null
              ? null
              : IAPError(source: 'google_play', code: 'purchase_error', message: error);
    expect(reportOf(details(PurchaseStatus.purchased)).purchase!.proof, 'p');
    expect(reportOf(details(PurchaseStatus.restored)).sale, Sale.bought);
    expect(reportOf(details(PurchaseStatus.pending)).sale, Sale.pending);
    expect(reportOf(details(PurchaseStatus.canceled, proof: '')).purchase, isNull);
    expect(
      reportOf(details(PurchaseStatus.error, error: 'BillingResponse.itemAlreadyOwned')).sale,
      Sale.owned,
    );
    expect(
      reportOf(details(PurchaseStatus.error, error: 'BillingResponse.networkError')).sale,
      Sale.failed,
    );
  });

  test('a purchase is finished only after the server took it', () async {
    server.onClaim = (_) {
      expect(door.finished, isEmpty);
      server.runs('team', 3);
    };
    expect(await open().buy(const Order('team', 3)), Deal.on);
    expect(door.asked, (order: door.asked!.order, account: 'org-1', instead: null, now: true));
    expect(door.finished, ['new']);
  });

  test('a refused purchase stays open and says why', () async {
    for (final (code, deal) in [
      ('store_other_subscription', Deal.twice),
      ('store_test_purchase', Deal.test),
      ('store_purchase_pending', Deal.pending),
    ]) {
      server.answers['new'] = ApiError(Trouble.conflict, status: 409, code: code);
      expect(await open().buy(const Order('team', 3)), deal);
    }
    expect(door.finished, isEmpty);
  });

  test('the store decides against it', () async {
    for (final (sale, deal) in [
      (Sale.canceled, Deal.canceled),
      (Sale.pending, Deal.pending),
      (Sale.failed, Deal.failed),
    ]) {
      door.result = Report(sale);
      expect(await open().buy(const Order('team', 3)), deal);
    }
    expect(server.claimed, isEmpty);
  });

  test('a smaller plan replaces the old purchase and waits', () async {
    server.runs('team', 3);
    door.has = [const Purchase('old', done: true)];
    server.onClaim = (proof) {
      if (proof != 'new') return;
      server.runs(
        'team',
        3,
        next: {
          'plan': 'essentials',
          'channels': 1,
          'billing_cycle': 'monthly',
          'at': '2027-01-24T10:00:00Z',
        },
      );
    };
    final shop = open();
    expect(await shop.buy(const Order('essentials', 1)), Deal.later);
    expect((door.asked!.instead, door.asked!.now), ('old', false));
    expect(await shop.buy(const Order('team', 4)), Deal.later);
    expect(door.asked!.now, isTrue);
  });

  test('nothing is opened when it would be paid twice or for somebody else', () async {
    server.runs('team', 3, store: 'paddle');
    expect(await open().buy(const Order('team', 4)), Deal.otherStore);

    server.runs('team', 3);
    expect(await open().buy(const Order('team', 4)), Deal.otherAccount);

    door.has = [const Purchase('theirs')];
    server.answers['theirs'] = const ApiError(
      Trouble.conflict,
      status: 409,
      code: 'store_purchase_elsewhere',
    );
    expect(await open().buy(const Order('team', 4)), Deal.elsewhere);
    expect(door.asked, isNull);
  });

  test('a store without products is closed, not broken', () async {
    door.sells = const {};
    expect(await open().buy(const Order('team', 3)), Deal.closed);
    expect(await open().restore(), Deal.nothing);
  });

  test('what was interrupted is finished by itself', () async {
    door.open_ = [const Purchase('left')];
    final shop = open();
    await pumpEventQueue();
    expect(door.finished, ['left'], reason: 'at the start of the app');

    server.answers['late'] = const ApiError(Trouble.offline);
    door.open_ = [const Purchase('late')];
    await shop.catchUp();
    expect(door.finished, ['left'], reason: 'no connection: it stays open');
    server.answers.clear();
    await shop.catchUp();
    expect(door.finished, ['left', 'late']);

    door.tell(const Report(Sale.bought, Purchase('approved by a parent')));
    await pumpEventQueue();
    expect(door.finished.last, 'approved by a parent');
  });
}
