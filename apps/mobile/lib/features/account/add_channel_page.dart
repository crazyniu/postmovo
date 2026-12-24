import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../plans/buy.dart';
import '../posts/posts_data.dart';
import '../start/know_page.dart';
import 'account_data.dart';
import 'channels_page.dart';
import 'connect.dart';

/// Connects one more channel and greets it, or opens the plans when this one needs more.
Future<bool> addChannel(BuildContext context, WidgetRef ref, Network network) async {
  final plan = ref.read(planProvider).value;
  if (plan != null && plan.sold && (plan.full || (network.platform == 'x' && !plan.hasX))) {
    if (!await offerChannel(context, ref, plan, network.platform) || !context.mounted) return false;
  }
  final ids = await connectNetwork(context, ref, network);
  if (ids == null || !context.mounted) return false;
  channelsChanged(ref);
  HapticFeedback.mediumImpact();
  final channels = await ref.read(channelsProvider.future);
  if (!context.mounted) return false;
  final name = channelOf(channels, ids.firstOrNull ?? '')?.name ?? networkName(network.platform);
  say(context, context.t.connectedNow(name));
  return true;
}

/// Every network, the best known first.
class AddChannelPage extends ConsumerStatefulWidget {
  const AddChannelPage({super.key});

  @override
  ConsumerState<AddChannelPage> createState() => _AddChannelPageState();
}

class _AddChannelPageState extends ConsumerState<AddChannelPage> {
  final _search = TextEditingController();
  String? _busy;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _connect(Network network) async {
    final first = ref.read(channelsProvider).value?.isEmpty ?? false;
    setState(() => _busy = network.platform);
    final done = await addChannel(context, ref, network);
    if (done && first && await wantsKnowPage(ref)) {
      if (mounted) context.pushReplacement('/know');
      return;
    }
    if (!mounted) return;
    setState(() => _busy = null);
    if (done) context.pop();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, state = ref.watch(networksProvider), all = state.value;
    final plan = ref.watch(planProvider).value, wanted = _search.text.trim().toLowerCase();
    final shown = [
      for (final n in all ?? const <Network>[])
        if (networkName(n.platform).toLowerCase().contains(wanted)) n,
    ];
    return PmPage(
      bar: NavBar(title: t.addChannel),
      children: [
        SearchField(
          controller: _search,
          hint: all == null ? t.search : t.networksCount(all.length),
          onChanged: (_) => setState(() {}),
        ),
        if (all == null)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(networksProvider))
              : const Skeleton([420])
        else if (shown.isEmpty)
          EmptyBox(icon: 'search', title: t.nothingFound)
        else
          RowCard([
            for (final n in shown)
              () {
                final closed = n.platform == 'x' && plan != null && !plan.hasX;
                return PmRow(
                  lead: NetworkMark(n.platform, size: 38),
                  title: networkName(n.platform),
                  sub: closed ? t.partOfPlans : _kind(context, n.platform),
                  end: Swap(
                    from: .4,
                    child: _busy == n.platform
                        ? SizedBox.square(
                            key: const ValueKey(true),
                            dimension: 20,
                            child: CircularProgressIndicator(strokeWidth: 2, color: c.brand),
                          )
                        : PmIcon(
                            closed ? 'lock' : 'plus',
                            size: 20,
                            color: closed ? c.ink3 : c.brandText,
                          ),
                  ),
                  onTap: _busy == null ? () => _connect(n) : null,
                );
              }(),
          ]),
      ],
    );
  }

  static String _kind(BuildContext context, String platform) {
    final t = context.t;
    return switch (platform) {
      'instagram' => t.kindInstagram,
      'facebook' => t.kindFacebook,
      'tiktok' => t.kindTiktok,
      'youtube' => t.kindYoutube,
      'x' => t.kindX,
      'linkedin' => t.kindLinkedin,
      'threads' || 'nostr' => t.kindThreads,
      'pinterest' => t.kindPinterest,
      'bluesky' => t.kindBluesky,
      'mastodon' => t.kindMastodon,
      'discord' => t.kindDiscord,
      'telegram' => t.kindTelegram,
      'slack' => t.kindSlack,
      'googlebusiness' => t.kindGoogle,
      'wordpress' => t.kindWordpress,
      'devto' || 'hashnode' => t.kindArticles,
      'tumblr' => t.kindTumblr,
      'twitch' || 'kick' => t.kindChat,
      'dribbble' => t.kindDribbble,
      'pixelfed' => t.kindPixelfed,
      'peertube' => t.kindPeertube,
      'lemmy' || 'piefed' => t.kindCommunities,
      'listmonk' => t.kindListmonk,
      'whop' => t.kindWhop,
      _ => '',
    };
  }
}

/// A network ended the sign-in of a channel: why, and the one key that mends it.
class SignInAgainPage extends ConsumerStatefulWidget {
  const SignInAgainPage(this.id, {super.key});

  final String id;

  @override
  ConsumerState<SignInAgainPage> createState() => _SignInAgainPageState();
}

class _SignInAgainPageState extends ConsumerState<SignInAgainPage> {
  bool _busy = false;

  Future<void> _go(Channel channel) async {
    setState(() => _busy = true);
    try {
      final networks = await ref.read(networksProvider.future);
      final network = networks.where((n) => n.platform == channel.platform).firstOrNull;
      if (network == null || !mounted) return;
      final ids = await connectNetwork(context, ref, network);
      if (ids == null || !mounted) return;
      channelsChanged(ref);
      postsChanged(ref);
      say(context, context.t.connectedNow(channel.name));
      context.pop();
    } catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, state = ref.watch(channelsProvider);
    final channel = channelOf(state.value, widget.id);
    if (channel == null) {
      return PmPage(
        bar: const NavBar(close: true),
        children: [
          if (state.isLoading)
            const Skeleton([120, 60])
          else
            EmptyBox(icon: 'plug', title: t.errorGone),
        ],
      );
    }
    final network = networkName(channel.platform);
    return PmPage(
      bar: const NavBar(close: true),
      foot: BigButton(t.signIn, busy: _busy, onTap: () => _go(channel)),
      children: [
        const SizedBox(height: 40),
        Center(
          child: Rise.pop(
            child: Avatar(
              url: channel.avatar,
              name: channel.name,
              platform: channel.platform,
              size: 96,
              ring: c.bg,
            ),
          ),
        ),
        Text(channel.name, textAlign: TextAlign.center, style: Ty.sub.on(c.ink3)),
        Text(t.signInAgainTitle(network), textAlign: TextAlign.center, style: Ty.title.on(c.ink)),
        Text(t.signInAgainText(network), textAlign: TextAlign.center, style: Ty.body.on(c.ink2)),
      ],
    );
  }
}
