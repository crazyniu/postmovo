import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:in_app_purchase/in_app_purchase.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/core/session.dart';
import 'package:postmovo/features/account/account_data.dart';
import 'package:postmovo/features/plans/plans_data.dart';
import 'package:postmovo/features/plans/products.dart';
import 'package:postmovo/features/plans/store.dart';
import 'package:postmovo/features/plans/store_door.dart';
import 'package:postmovo/models/people.dart';

import 'fakes.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  late FakeServer server;
  late FakeDoor door;

  Cashier open() {
    final box = ProviderContainer(
      overrides: [
        sessionProvider.overrideWith(SignedIn.new),
        apiProvider.overrideWithValue(server),
        storeDoorProvider.overrideWithValue(door),
        workspaceProvider.overrideWith((_) async => Workspace.of({'id': 'ws-1', 'name': 'Studio'})),
      ],
    );
    addTearDown(box.dispose);
    return box.read(cashierProvider);
  }

  setUp(() {
    server = FakeServer();
    door = FakeDoor();
  });

  test('six products, each with the name the server knows', () {
    expect(
      [for (final o in allProducts) o.id],
      [
        'essentialsmonthly',
        'essentialsyearly',
        'teammonthly',
        'teamyearly',
        'agencymonthly',
        'agencyyearly',
      ],
    );
    for (final order in allProducts) {
      expect(orderOf(order.id), order);
    }
    expect(orderOf('postmovo'), isNull);
  });

  test('only a larger plan, or a year instead of a month, starts at once', () {
    const team = Order('team'), yearly = Order('team', yearly: true);
    expect(const Order('agency').outranks(yearly), isTrue);
    expect(team.outranks(const Order('essentials', yearly: true)), isTrue);
    expect(const Order('essentials', yearly: true).outranks(team), isFalse);
    expect(yearly.outranks(team), isTrue);
    expect(team.outranks(yearly), isFalse);
    expect(team.outranks(team), isFalse);
  });

  test('the free time of a store', () {
    expect(
      [
        for (final p in const ['P14D', 'P2W', 'P1M', 'P1W3D', '']) daysOf(p),
      ],
      [14, 14, 30, 10, 0],
    );
    const price = Price(r'$39.00', 39, 'USD', freeDays: 14);
    Plan plan({required bool trial, Json? subscription}) => Plan({
      'plan': 'none',
      'trial': {'available': trial},
      'subscription': subscription,
    });
    // The tests run as on Android.
    expect(freeDays(plan(trial: true), price), 14);
    expect(freeDays(plan(trial: false), price), 0, reason: 'this account had its trial');
    expect(freeDays(plan(trial: true, subscription: {'store': 'google_play'}), price), 0);
    expect(freeDays(plan(trial: true), null), 0);
    debugDefaultTargetPlatformOverride = TargetPlatform.iOS;
    expect(freeDays(plan(trial: false), price), 14, reason: 'Apple gives it all the same');
    debugDefaultTargetPlatformOverride = null;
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
      server.runs('team');
    };
    expect(await open().buy(const Order('team')), Deal.on);
    expect(door.asked, (
      order: const Order('team'),
      account: 'org-1',
      instead: null,
      now: true,
      trial: false,
      trialing: false,
    ));
    expect(door.finished, ['new']);
  });

  test('a refused purchase stays open and says why', () async {
    for (final (code, deal) in [
      ('store_other_subscription', Deal.twice),
      ('store_test_purchase', Deal.test),
      ('store_purchase_pending', Deal.pending),
    ]) {
      server.answers['new'] = ApiError(Trouble.conflict, status: 409, code: code);
      expect(await open().buy(const Order('team')), deal);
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
      expect(await open().buy(const Order('team')), deal);
    }
    expect(server.claimed, isEmpty);
  });

  test(
    'a trial is asked for while the account has one, and a change keeps the rest of it',
    () async {
      server
        ..plan = {
          ...server.plan,
          'plan': 'none',
          'trial': {'available': true, 'active': false, 'days': 14},
        }
        ..onClaim = (_) => server.runs('team', trial: true);
      final shop = open();
      expect(await shop.buy(const Order('team')), Deal.on);
      expect((door.asked!.trial, door.asked!.trialing), (true, false));

      door.has = [const Purchase('old', done: true)];
      server.onClaim = (proof) => server.runs(proof == 'new' ? 'agency' : 'team', trial: true);
      expect(await shop.buy(const Order('agency')), Deal.on);
      expect((door.asked!.trial, door.asked!.trialing, door.asked!.instead), (false, true, 'old'));
    },
  );

  test('a smaller plan replaces the old purchase and waits', () async {
    server.runs('team');
    door.has = [const Purchase('old', done: true)];
    server.onClaim = (proof) {
      if (proof != 'new') return;
      server.runs(
        'team',
        next: {
          'plan': 'essentials',
          'channels': 5,
          'billing_cycle': 'monthly',
          'at': '2027-01-24T10:00:00Z',
        },
      );
    };
    final shop = open();
    expect(await shop.buy(const Order('essentials')), Deal.later);
    expect((door.asked!.instead, door.asked!.now), ('old', false));
    expect(Plan(server.plan).next!.order, const Order('essentials'));
    await shop.buy(const Order('agency'));
    expect(door.asked!.now, isTrue);
  });

  test('nothing is opened when it would be paid twice or for somebody else', () async {
    server.runs('team', store: 'paddle');
    expect(await open().buy(const Order('agency')), Deal.otherStore);

    server.runs('team');
    expect(await open().buy(const Order('agency')), Deal.otherAccount);

    door.has = [const Purchase('theirs')];
    server.answers['theirs'] = const ApiError(
      Trouble.conflict,
      status: 409,
      code: 'store_purchase_elsewhere',
    );
    expect(await open().buy(const Order('agency')), Deal.elsewhere);
    expect(door.asked, isNull);
  });

  test('a store without products is closed, not broken', () async {
    door.sells = const {};
    expect(await open().buy(const Order('team')), Deal.closed);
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
