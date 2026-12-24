import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../account/account_page.dart';
import '../account/add_channel_page.dart';
import 'know_page.dart';

/// The one step a new account needs before anything can go out.
class FirstChannelPage extends ConsumerStatefulWidget {
  const FirstChannelPage({super.key});

  @override
  ConsumerState<FirstChannelPage> createState() => _FirstChannelPageState();
}

class _FirstChannelPageState extends ConsumerState<FirstChannelPage> {
  String? _busy;

  Future<void> _connect(Network network) async {
    setState(() => _busy = network.platform);
    final done = await addChannel(context, ref, network);
    if (done && await wantsKnowPage(ref)) {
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
    final plan = ref.watch(planProvider).value;
    final first = all?.take(9).toList() ?? const <Network>[],
        more = all?.skip(9).toList() ?? const <Network>[];
    return PmPage(
      gap: 0,
      children: [
        Align(
          alignment: AlignmentDirectional.centerEnd,
          child: TextAction(t.skip, color: c.ink2, onTap: () => context.pop()),
        ),
        const SizedBox(height: 6),
        Text(t.whereTitle, style: Ty.large.on(c.ink)),
        const SizedBox(height: 4),
        Text(t.whereText, style: Ty.body.on(c.ink2)),
        const SizedBox(height: 22),
        if (all == null)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(networksProvider))
              : const Skeleton([108, 108, 108], gap: 10)
        else ...[
          for (var row = 0; row < first.length; row += 3)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: Row(
                spacing: 10,
                children: [
                  for (var i = row; i < row + 3; i++)
                    Expanded(
                      child: i < first.length
                          ? Rise.pop(
                              order: i,
                              child: _Tile(
                                first[i],
                                closed: first[i].platform == 'x' && plan != null && !plan.hasX,
                                busy: _busy == first[i].platform,
                                onTap: _busy == null ? () => _connect(first[i]) : null,
                              ),
                            )
                          : const SizedBox.shrink(),
                    ),
                ],
              ),
            ),
          if (more.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 14),
              child: PmCard(
                padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
                onTap: () => context.pushReplacement('/channels/add'),
                child: Row(
                  children: [
                    for (final n in more.take(4))
                      Align(
                        widthFactor: .76,
                        child: Container(
                          padding: const EdgeInsets.all(2),
                          decoration: BoxDecoration(
                            color: c.card,
                            borderRadius: BorderRadius.circular(11),
                          ),
                          child: NetworkMark(n.platform, size: 28),
                        ),
                      ),
                    const SizedBox(width: 18),
                    Expanded(child: Text(t.moreNetworks(more.length), style: Ty.subM.on(c.ink))),
                    PmIcon('chevron-right', size: 18, color: c.ink3, flip: true),
                  ],
                ),
              ),
            ),
          const SizedBox(height: 28),
          Hint('shield-check', t.ownPageHint),
        ],
      ],
    );
  }
}

class _Tile extends StatelessWidget {
  const _Tile(this.network, {required this.closed, required this.busy, required this.onTap});

  final Network network;
  final bool closed, busy;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return PmCard(
      onTap: onTap,
      color: closed ? c.card.withValues(alpha: .6) : null,
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 17),
      child: Column(
        spacing: 9,
        children: [
          SizedBox.square(
            dimension: 44,
            child: Swap(
              child: busy
                  ? Padding(
                      key: const ValueKey(true),
                      padding: const EdgeInsets.all(11),
                      child: CircularProgressIndicator(strokeWidth: 2.5, color: c.brand),
                    )
                  : Opacity(
                      opacity: closed ? .6 : 1,
                      child: NetworkMark(network.platform, size: 44),
                    ),
            ),
          ),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            spacing: 4,
            children: [
              if (closed) PmIcon('lock', size: 13, color: c.ink3),
              Flexible(
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(
                    closed ? context.t.xPaid : networkName(network.platform),
                    style: Ty.subM.on(closed ? c.ink3 : c.ink),
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
