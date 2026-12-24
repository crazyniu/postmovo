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
import '../features/reminders/ready_page.dart';
import '../features/start/email_page.dart';
import '../features/start/first_channel_page.dart';
import '../features/start/know_page.dart';
import '../features/start/welcome_page.dart';
import '../models/post.dart';
import '../ui/shell.dart';
import '../ui/tokens.dart';
import 'session.dart';

/// How a page comes: from the side for the next step, from below for a piece of work of its own
/// (writing, the account, the plans), or fading in.
enum Way { side, up, fade }

class WayPage<T> extends Page<T> {
  const WayPage(this.way, {super.key, required this.child});

  final Way way;
  final Widget child;

  @override
  Route<T> createRoute(BuildContext context) => _WayRoute(this);
}

class _WayRoute<T> extends PageRoute<T> {
  _WayRoute(WayPage<T> page) : super(settings: page, fullscreenDialog: page.way == Way.up);

  WayPage<T> get _page => settings as WayPage<T>;

  // Kept for the life of the page: one that is turned back halfway goes on from where it is.
  CurvedAnimation? _come, _go;

  @override
  void dispose() {
    _come?.dispose();
    _go?.dispose();
    super.dispose();
  }

  @override
  Color? get barrierColor => null;

  @override
  String? get barrierLabel => null;

  @override
  bool get maintainState => true;

  @override
  Duration get transitionDuration => switch (_page.way) {
    Way.side => Motion.push,
    Way.up => Motion.sheet,
    Way.fade => const Duration(milliseconds: 350),
  };

  @override
  Duration get reverseTransitionDuration => Motion.pop;

  /// This page makes way only for one from the side; one from below covers it where it lies.
  @override
  bool canTransitionTo(TransitionRoute<dynamic> next) =>
      next is _WayRoute && next._page.way == Way.side;

  @override
  Widget buildPage(BuildContext context, Animation<double> _, Animation<double> _) =>
      Semantics(scopesRoute: true, explicitChildNodes: true, child: _page.child);

  @override
  Widget buildTransitions(
    BuildContext context,
    Animation<double> incoming,
    Animation<double> outgoing,
    Widget child,
  ) {
    if (context.calm || _page.way == Way.fade) {
      return FadeTransition(
        opacity: incoming,
        child: context.calm ? child : _aside(context, outgoing, child),
      );
    }
    return SlideTransition(
      position: (_come ??= _glide(incoming)).drive(
        Tween(
          begin: _page.way == Way.up ? const Offset(0, 1) : Offset(_turn(context), 0),
          end: Offset.zero,
        ),
      ),
      child: _aside(context, outgoing, child),
    );
  }

  /// The old page moves a third of the way and dims a little.
  Widget _aside(BuildContext context, Animation<double> outgoing, Widget child) {
    final go = _go ??= _glide(outgoing);
    return SlideTransition(
      position: go.drive(Tween(begin: Offset.zero, end: Offset(-.3 * _turn(context), 0))),
      child: DecoratedBoxTransition(
        position: DecorationPosition.foreground,
        decoration: go.drive(
          DecorationTween(
            begin: const BoxDecoration(color: Color(0x00170D38)),
            end: const BoxDecoration(color: Color(0x1F170D38)),
          ),
        ),
        child: child,
      ),
    );
  }

  static double _turn(BuildContext context) =>
      Directionality.of(context) == TextDirection.rtl ? -1 : 1;

  static CurvedAnimation _glide(Animation<double> of) =>
      CurvedAnimation(parent: of, curve: Motion.glide, reverseCurve: Motion.glide.flipped);
}

GoRoute side(
  String path,
  Widget Function(BuildContext, GoRouterState) build, {
  List<RouteBase> routes = const [],
}) => GoRoute(
  path: path,
  parentNavigatorKey: rootKey,
  pageBuilder: (context, state) =>
      WayPage(Way.side, key: state.pageKey, child: build(context, state)),
  routes: routes,
);

GoRoute rising(
  String path,
  Widget Function(BuildContext, GoRouterState) build, {
  List<RouteBase> routes = const [],
}) => GoRoute(
  path: path,
  parentNavigatorKey: rootKey,
  pageBuilder: (context, state) =>
      WayPage(Way.up, key: state.pageKey, child: build(context, state)),
  routes: routes,
);

final rootKey = GlobalKey<NavigatorState>();

/// What is sold, and what buying it leads to.
final planRoutes = [
  rising(
    '/plans',
    (_, s) =>
        PlansPage(network: s.extra as String?, sending: s.uri.queryParameters['for'] == 'post'),
  ),
  side('/plans/compare', (_, s) => ComparePage(first: s.extra as String? ?? 'essentials')),
  rising('/plans/change', (_, s) => ChoosePlanPage(start: s.extra as Order?)),
  rising('/plans/payment', (_, _) => const PaymentFailedPage()),
  rising('/plans/trial-ended', (_, _) => const TrialEndedPage()),
  rising('/plans/done', (_, s) => PlanDonePage(network: s.extra as String?)),
];

final routerProvider = Provider<GoRouter>((ref) {
  final changed = ValueNotifier(0);
  ref
    ..listen(sessionProvider.select((s) => s.state), (_, _) => changed.value++)
    ..onDispose(changed.dispose);
  final router = GoRouter(
    navigatorKey: rootKey,
    initialLocation: '/launch',
    refreshListenable: changed,
    redirect: (context, state) {
      final session = ref.read(sessionProvider).state, at = state.matchedLocation;
      if (session == SessionState.starting) {
        return at == '/launch' ? null : '/launch';
      }
      final outside = at.startsWith('/welcome') || at == '/launch';
      if (session == SessionState.signedOut) return at.startsWith('/welcome') ? null : '/welcome';
      return outside ? '/posts' : null;
    },
    // A newer push or link can name a page this version does not have.
    onException: (_, _, router) => router.go('/posts'),
    routes: [
      GoRoute(
        path: '/launch',
        // Only the ground: the launch curtain lies over it.
        pageBuilder: (_, state) => WayPage(
          Way.fade,
          key: state.pageKey,
          child: const ColoredBox(color: Palette.launch),
        ),
      ),
      GoRoute(
        path: '/welcome',
        pageBuilder: (_, state) =>
            WayPage(Way.fade, key: state.pageKey, child: const WelcomePage()),
        routes: [
          side('email', (_, s) => EmailPage(email: s.extra as String?)),
          side('join', (_, s) => EmailPage(join: true, email: s.extra as String?)),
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
      rising('/know', (_, _) => const KnowPage()),
      rising(
        '/ready/:id',
        (_, s) => ReadyPage(s.pathParameters['id']!, channelId: s.uri.queryParameters['channel']),
      ),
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
      ...planRoutes,
      StatefulShellRoute(
        pageBuilder: (_, state, shell) => WayPage(Way.fade, key: state.pageKey, child: shell),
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
