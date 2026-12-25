import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/core/router.dart';
import 'package:postmovo/core/session.dart';
import 'package:postmovo/features/account/account_data.dart';
import 'package:postmovo/features/plans/buy.dart';
import 'package:postmovo/features/plans/plans_data.dart';
import 'package:postmovo/features/plans/store.dart';
import 'package:postmovo/features/plans/store_door.dart';
import 'package:postmovo/l10n/strings.dart';
import 'package:postmovo/models/people.dart';
import 'package:postmovo/ui/tokens.dart';

import 'fakes.dart';

/// Buying a plan as a person does it: from the post or the channel that needs one, and back to it.
void main() {
  late FakeServer server;
  late FakeDoor door;
  late int tries;
  Object? outcome;

  setUpAll(() async {
    // With the test font every letter is a square, and nothing fits.
    for (final MapEntry(key: family, value: weights) in const {
      'Manrope': ['Bold', 'ExtraBold'],
      'Inter': ['Regular', 'Medium', 'SemiBold'],
    }.entries) {
      final font = FontLoader(family);
      for (final weight in weights) {
        font.addFont(rootBundle.load('assets/fonts/$family-$weight.ttf'));
      }
      await font.load();
    }
  });

  setUp(() {
    server = FakeServer();
    door = FakeDoor();
    tries = 0;
    outcome = null;
  });

  /// Sends a post, which the server refuses without a plan.
  Future<String> send() async {
    tries++;
    if (server.plan['plan'] != 'none') return 'sent';
    throw const ApiError(Trouble.notAllowed, status: 402, code: 'plan_required');
  }

  /// Opens a page with one key for [act], on a small phone.
  Future<void> open(
    WidgetTester tester,
    Future<Object?> Function(BuildContext context, WidgetRef ref) act,
  ) async {
    tester.view
      ..devicePixelRatio = 2
      ..physicalSize = const Size(720, 1280);
    addTearDown(tester.view.reset);
    final router = GoRouter(
      navigatorKey: rootKey,
      routes: [
        GoRoute(
          path: '/',
          builder: (_, _) => Consumer(
            builder: (context, ref, _) {
              ref.watch(planProvider);
              return Scaffold(
                body: TextButton(
                  onPressed: () async {
                    try {
                      outcome = await act(context, ref);
                    } on ApiError catch (e) {
                      outcome = e.code;
                    }
                  },
                  child: const Text('Go'),
                ),
              );
            },
          ),
        ),
        ...planRoutes,
      ],
    );
    addTearDown(router.dispose);
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          sessionProvider.overrideWith(SignedIn.new),
          apiProvider.overrideWithValue(server),
          storeDoorProvider.overrideWithValue(door),
          workspaceProvider.overrideWith(
            (_) async => Workspace.of({'id': 'ws-1', 'name': 'Studio'}),
          ),
        ],
        child: MaterialApp.router(
          theme: themeOf(Palette.light),
          supportedLocales: Strings.supportedLocales,
          localizationsDelegates: Strings.localizationsDelegates,
          routerConfig: router,
          builder: (context, child) => MediaQuery(
            data: MediaQuery.of(context).copyWith(disableAnimations: true),
            child: child!,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Go'));
    await tester.pumpAndSettle();
  }

  Future<void> press(WidgetTester tester, String label) async {
    await tester.ensureVisible(find.text(label));
    await tester.pumpAndSettle();
    await tester.tap(find.text(label));
    await tester.pumpAndSettle();
  }

  Json planOf(String plan, {required int channels, int people = 1, bool x = true}) => {
    ...server.plan,
    'plan': plan,
    'plan_after': plan,
    'connected_channels': channels,
    'members': people,
    'limits': {'channels': plan == 'free' ? 3 : 15, 'x': x},
    'trial': {'available': true, 'active': false, 'days': 30},
    'checkout_available': true,
  };

  testWidgets('a post waits for a plan and goes out by itself once the trial runs', (tester) async {
    server
      ..plan = planOf('none', channels: 6)
      ..networks = ['bluesky', 'mastodon', 'discord', 'tumblr', 'threads', 'x']
      ..onClaim = (_) => server.runs('team', trial: true);
    await open(tester, (context, ref) => withPlan(context, ref, send));
    expect(find.text('It’s ready. Choose a plan and it goes out by itself.'), findsOneWidget);
    expect(
      find.textContaining(r'Then $39 a month until you cancel in Google Play'),
      findsOneWidget,
    );

    await press(tester, 'Start 30 days free');
    expect((door.asked?.order, door.asked?.trial), (const Order('team'), true));
    expect((outcome, tries), ('sent', 2));
    expect(find.text('Go'), findsOneWidget, reason: 'back where the post was sent');
  });

  testWidgets('on an iPhone the terms name the App Store as English does', (tester) async {
    debugDefaultTargetPlatformOverride = TargetPlatform.iOS;
    server.plan = planOf('none', channels: 6);
    await open(tester, (context, ref) => withPlan(context, ref, send));
    expect(
      find.textContaining(r'Then $39 a month until you cancel in the App Store.'),
      findsOneWidget,
    );
    debugDefaultTargetPlatformOverride = null;
  });

  testWidgets('without a plan the post stays where it is', (tester) async {
    server.plan = planOf('none', channels: 1);
    await open(tester, (context, ref) => withPlan(context, ref, send));
    await tester.tap(find.bySemanticsLabel('Close'));
    await tester.pumpAndSettle();
    expect((outcome, tries), ('plan_required', 1));
  });

  testWidgets('a network that needs a plan is connected after it was bought', (tester) async {
    door.sells = {
      for (final MapEntry(:key, :value) in door.sells.entries)
        key: Price(value.text, value.amount, value.currency),
    };
    server
      ..plan = planOf('free', channels: 2, x: false)
      ..networks = ['bluesky', 'mastodon']
      ..onClaim = (_) => server.runs('essentials');
    await open(
      tester,
      (context, ref) => offerChannel(context, ref, ref.read(planProvider).value!, 'x'),
    );
    expect(find.text('X needs a paid plan'), findsOneWidget);
    expect(find.text(r'Essentials holds 5 channels for $19 a month.'), findsOneWidget);
    expect(find.text('100 posts a month on X'), findsOneWidget);

    await press(tester, 'See plans');
    await press(tester, r'Get Essentials for $19 a month');
    expect(find.text('You’re on Essentials'), findsOneWidget);
    await press(tester, 'Connect X');
    expect(outcome, isTrue);
    expect(find.text('Go'), findsOneWidget);
  });

  testWidgets('a smaller plan says what it costs the others', (tester) async {
    server
      ..plan = planOf('team', channels: 7, people: 3)
      ..runs('team')
      ..networks = ['bluesky'];
    await open(tester, (context, _) => context.push('/plans'));
    expect(find.text('Move to Agency'), findsOneWidget);
    await press(tester, 'Change plan');
    expect(find.text('2 channels will be locked'), findsOneWidget);
    expect(find.text('For one person: the others lose access'), findsOneWidget);
    await press(tester, 'Compare plans');
    expect(find.text('1,000'), findsOneWidget);
    await press(tester, 'Agency');
    await press(tester, 'Choose Agency');
    expect(find.text(r'Get Agency for $99 a month'), findsOneWidget);
  });
}
