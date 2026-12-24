import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../features/account/account_page.dart';
import '../features/account/add_channel_page.dart';
import '../features/account/approvals_page.dart';
import '../features/account/assistants_page.dart';
import '../features/account/channels_page.dart';
import '../features/account/notifications_page.dart';
import '../features/account/settings_page.dart';
import '../features/account/times_page.dart';
import '../features/community/comment_page.dart';
import '../features/community/community_page.dart';
import '../features/compose/compose_page.dart';
import '../features/compose/drafts_page.dart';
import '../features/ideas/idea_page.dart';
import '../features/ideas/ideas_page.dart';
import '../features/insights/insights_page.dart';
import '../features/plans/choose_page.dart';
import '../features/plans/plans_data.dart';
import '../features/plans/your_plan_page.dart';
import '../features/posts/post_page.dart';
import '../features/posts/posts_page.dart';
import '../features/start/email_page.dart';
import '../features/start/first_channel_page.dart';
import '../features/start/launch_page.dart';
import '../features/start/welcome_page.dart';
import '../models/post.dart';
import '../ui/shell.dart';
import '../ui/tokens.dart';
import 'session.dart';

/// Pages from the side: the old page moves a third of the way and dims a little.
class SidePage<T> extends CustomTransitionPage<T> {
  SidePage({required super.child, super.key, super.name})
    : super(
        transitionDuration: Motion.push,
        reverseTransitionDuration: Motion.pop,
        transitionsBuilder: (context, incoming, outgoing, child) {
          if (context.calm) return FadeTransition(opacity: incoming, child: child);
          final turn = Directionality.of(context) == TextDirection.rtl ? -1.0 : 1.0;
          final come = CurvedAnimation(
            parent: incoming,
            curve: Motion.glide,
            reverseCurve: Motion.glide.flipped,
          );
          final go = CurvedAnimation(
            parent: outgoing,
            curve: Motion.glide,
            reverseCurve: Motion.glide.flipped,
          );
          return SlideTransition(
            position: Tween(begin: Offset.zero, end: Offset(-.3 * turn, 0)).animate(go),
            child: SlideTransition(
              position: Tween(begin: Offset(turn, 0), end: Offset.zero).animate(come),
              child: child,
            ),
          );
        },
      );
}

/// Whole pages from below: writing, the account, the plans.
class RisingPage<T> extends CustomTransitionPage<T> {
  RisingPage({required super.child, super.key, super.name})
    : super(
        fullscreenDialog: true,
        transitionDuration: Motion.sheet,
        reverseTransitionDuration: Motion.pop,
        transitionsBuilder: (context, incoming, _, child) => context.calm
            ? FadeTransition(opacity: incoming, child: child)
            : SlideTransition(
                position: Tween(begin: const Offset(0, 1), end: Offset.zero).animate(
                  CurvedAnimation(
                    parent: incoming,
                    curve: Motion.glide,
                    reverseCurve: Motion.glide.flipped,
                  ),
                ),
                child: child,
              ),
      );
}

class FadePage<T> extends CustomTransitionPage<T> {
  FadePage({required super.child, super.key, super.name})
    : super(
        transitionDuration: const Duration(milliseconds: 350),
        transitionsBuilder: (_, incoming, _, child) =>
            FadeTransition(opacity: incoming, child: child),
      );
}

GoRoute side(
  String path,
  Widget Function(BuildContext, GoRouterState) build, {
  List<RouteBase> routes = const [],
}) => GoRoute(
  path: path,
  parentNavigatorKey: rootKey,
  pageBuilder: (context, state) => SidePage(key: state.pageKey, child: build(context, state)),
  routes: routes,
);

GoRoute rising(
  String path,
  Widget Function(BuildContext, GoRouterState) build, {
  List<RouteBase> routes = const [],
}) => GoRoute(
  path: path,
  parentNavigatorKey: rootKey,
  pageBuilder: (context, state) => RisingPage(key: state.pageKey, child: build(context, state)),
  routes: routes,
);

final rootKey = GlobalKey<NavigatorState>();

/// The plane has flown in; until then the launch page stays.
class LaunchNotifier extends Notifier<bool> {
  @override
  bool build() => false;
  void done() => state = true;
}

final launchedProvider = NotifierProvider<LaunchNotifier, bool>(LaunchNotifier.new);

final routerProvider = Provider<GoRouter>((ref) {
  final changed = ValueNotifier(0);
  ref
    ..listen(sessionProvider.select((s) => s.state), (_, _) => changed.value++)
    ..listen(launchedProvider, (_, _) => changed.value++)
    ..onDispose(changed.dispose);
  final router = GoRouter(
    navigatorKey: rootKey,
    initialLocation: '/launch',
    refreshListenable: changed,
    redirect: (context, state) {
      final session = ref.read(sessionProvider).state, at = state.matchedLocation;
      if (!ref.read(launchedProvider) || session == SessionState.starting) {
        return at == '/launch' ? null : '/launch';
      }
      final outside = at.startsWith('/welcome') || at == '/launch';
      if (session == SessionState.signedOut) return at.startsWith('/welcome') ? null : '/welcome';
      return outside ? '/posts' : null;
    },
    routes: [
      GoRoute(
        path: '/launch',
        pageBuilder: (_, state) => FadePage(key: state.pageKey, child: const LaunchPage()),
      ),
      GoRoute(
        path: '/welcome',
        pageBuilder: (_, state) => FadePage(key: state.pageKey, child: const WelcomePage()),
        routes: [
          side('email', (_, _) => const EmailPage()),
          side('join', (_, _) => const EmailPage(join: true)),
          side('forgot', (_, state) => ForgotPage(email: state.extra as String? ?? '')),
          side('code', (_, state) => CodePage(state.extra! as CodeRequest)),
          side('before', (_, _) => const BeforePage()),
        ],
      ),
      side('/post/:id', (_, s) => PostPage(s.pathParameters['id']!, known: s.extra as Post?)),
      rising('/drafts', (_, _) => const DraftsPage()),
      rising(
        '/compose',
        (_, s) => ComposePage(
          start: switch (s.extra) {
            final ComposeStart start => start,
            final DateTime at => ComposeStart(at: at),
            final Post post => ComposeStart(copyOf: post.id),
            _ => const ComposeStart(),
          },
        ),
      ),
      rising('/compose/:id', (_, s) => ComposePage(id: s.pathParameters['id'])),
      rising('/ideas/new', (_, _) => const IdeaPage()),
      rising('/ideas/:id', (_, s) => IdeaPage(id: s.pathParameters['id'])),
      side('/community/:id', (_, s) => CommentPage(s.pathParameters['id']!)),
      rising('/first-channel', (_, _) => const FirstChannelPage()),
      rising('/account', (_, _) => const AccountPage()),
      rising('/notifications', (_, _) => const NotificationsPage()),
      side('/channels', (_, _) => const ChannelsPage()),
      side('/channels/add', (_, _) => const AddChannelPage()),
      rising('/channels/:id/sign-in', (_, s) => SignInAgainPage(s.pathParameters['id']!)),
      side('/posting-times', (_, s) => TimesPage(channelId: s.extra as String?)),
      side('/approvals', (_, _) => const ApprovalsPage()),
      side('/assistants', (_, _) => const AssistantsPage()),
      side('/settings', (_, _) => const SettingsPage()),
      side('/settings/delete', (_, _) => const DeleteAccountPage()),
      rising('/plans', (_, s) => PlansPage(network: s.extra as String?)),
      side('/plans/compare', (_, s) => ComparePage(first: s.extra as String? ?? 'essentials')),
      rising('/plans/change', (_, s) => ChoosePlanPage(start: s.extra as Order?)),
      rising('/plans/payment', (_, _) => const PaymentFailedPage()),
      rising('/plans/trial-ended', (_, _) => const TrialEndedPage()),
      rising('/plans/done', (_, s) => PlanDonePage(network: s.extra as String?)),
      StatefulShellRoute(
        pageBuilder: (_, state, shell) => FadePage(key: state.pageKey, child: shell),
        navigatorContainerBuilder: (_, shell, children) => Shell(shell: shell, pages: children),
        builder: null,
        branches: [
          StatefulShellBranch(
            routes: [GoRoute(path: '/posts', builder: (_, _) => const PostsPage())],
          ),
          StatefulShellBranch(
            routes: [GoRoute(path: '/ideas', builder: (_, _) => const IdeasPage())],
          ),
          StatefulShellBranch(
            routes: [GoRoute(path: '/community', builder: (_, _) => const CommunityPage())],
          ),
          StatefulShellBranch(
            routes: [GoRoute(path: '/insights', builder: (_, _) => const InsightsPage())],
          ),
        ],
      ),
    ],
  );
  ref.onDispose(router.dispose);
  return router;
});
