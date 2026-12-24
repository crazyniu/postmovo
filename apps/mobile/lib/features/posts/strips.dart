import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../compose/kept.dart';

/// A word above the day: opens from above so that it is not missed.
class _Strip extends StatelessWidget {
  const _Strip({required this.color, required this.children, this.onTap});

  final Color color;
  final List<Widget> children;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final strip = Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(Radii.m)),
      child: Row(spacing: 10, children: children),
    );
    return TweenAnimationBuilder(
      tween: Tween(begin: context.calm ? 1.0 : 0.0, end: 1.0),
      duration: const Duration(milliseconds: 400),
      curve: Motion.settle,
      builder: (_, v, child) => ClipRect(
        child: Align(alignment: Alignment.bottomCenter, heightFactor: v, child: child),
      ),
      child: Padding(
        padding: const EdgeInsets.only(top: 12),
        child: onTap == null ? strip : Press(onTap: onTap, child: strip),
      ),
    );
  }
}

/// A post that did not arrive.
class FailureStrip extends StatelessWidget {
  const FailureStrip(this.post, {super.key, required this.more, required this.onTap});

  final Post post;
  final int more;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, outlet = post.outlets.where((o) => o.isFailed).firstOrNull;
    final network = networkName(outlet?.platform ?? '');
    return _Strip(
      color: c.badSoft,
      onTap: onTap,
      children: [
        PmIcon('triangle-alert', size: 20, color: c.bad),
        Expanded(
          child: Text(
            more > 0
                ? t.failedMany(more + 1)
                : post.at == null
                ? t.failedOn(network)
                : t.failedOnDay(context.dayWord(post.at!), network),
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: Ty.subM.on(c.bad),
          ),
        ),
        Text(t.fix, style: Ty.subS.on(c.bad)),
        PmIcon('chevron-right', size: 16, color: c.bad, flip: true),
      ],
    );
  }
}

/// The renewal failed; the posts still go out for a few days.
class PaymentStrip extends StatelessWidget {
  const PaymentStrip({super.key});

  @override
  Widget build(BuildContext context) => _Strip(
    color: context.c.warnSoft,
    onTap: () => context.push('/plans/payment'),
    children: [
      PmIcon('credit-card', size: 20, color: context.c.warn),
      Expanded(child: Text(context.t.paymentStrip, style: Ty.subM.on(context.c.warn))),
      PmIcon('chevron-right', size: 16, color: context.c.warn, flip: true),
    ],
  );
}

/// Posts somebody sent for this person's OK.
class ApprovalStrip extends StatelessWidget {
  const ApprovalStrip(this.count, {super.key});

  final int count;

  @override
  Widget build(BuildContext context) => _Strip(
    color: context.c.soft,
    onTap: () => context.push('/approvals'),
    children: [
      PmIcon('circle-check', size: 20, color: context.c.brandText),
      Expanded(child: Text(context.t.waitingForYou(count), style: Ty.subM.on(context.c.brandText))),
      PmIcon('chevron-right', size: 16, color: context.c.brandText, flip: true),
    ],
  );
}

/// Posts this phone still has to bring to the server.
class KeptStrip extends StatelessWidget {
  const KeptStrip(this.kept, {super.key});

  final List<Kept> kept;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, asks = kept.where((k) => k.asks).length;
    final color = asks > 0 ? c.warn : c.brandText;
    return _Strip(
      color: asks > 0 ? c.warnSoft : c.soft,
      onTap: () => context.push('/drafts'),
      children: [
        PmIcon(asks > 0 ? 'triangle-alert' : 'smartphone', size: 20, color: color),
        Expanded(
          child: Text(
            asks > 0 ? t.keptAsks(asks) : t.keptWaiting(kept.length),
            style: Ty.subM.on(color),
          ),
        ),
        PmIcon('chevron-right', size: 16, color: color, flip: true),
      ],
    );
  }
}

class OfflineStrip extends StatelessWidget {
  const OfflineStrip({super.key});

  @override
  Widget build(BuildContext context) => _Strip(
    color: context.c.warnSoft,
    children: [
      PmIcon('plug', size: 20, color: context.c.warn),
      Expanded(child: Text(context.t.offlineStrip, style: Ty.subM.on(context.c.warn))),
    ],
  );
}

/// Shown until it is closed or followed, then never again on this phone.
class AssistantHint extends Notifier<bool> {
  static const _key = 'assistant_hint_seen';

  @override
  bool build() {
    SharedPreferences.getInstance().then((saved) => state = !(saved.getBool(_key) ?? false));
    return false;
  }

  Future<void> close() async {
    state = false;
    await (await SharedPreferences.getInstance()).setBool(_key, true);
  }
}

final assistantHintProvider = NotifierProvider<AssistantHint, bool>(AssistantHint.new);

/// Once somebody has posted a few times by hand, one word about the other way.
class AssistantStrip extends ConsumerWidget {
  const AssistantStrip({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, hint = ref.read(assistantHintProvider.notifier);
    final connected = ref.watch(assistantsProvider).value;
    if (connected == null || connected.isNotEmpty) return const SizedBox.shrink();
    return _Strip(
      color: c.soft,
      children: [
        IconTile('sparkles', color: Palette.onBrand, ground: c.brand),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(t.planByAsking, style: Ty.bodyS.on(c.ink)),
              Text(t.planByAskingSub, style: Ty.sub.on(c.ink2)),
            ],
          ),
        ),
        SmallButton(
          t.seeHow,
          kind: Kind.solid,
          onTap: () {
            context.push('/assistants');
            hint.close();
          },
        ),
        Press(
          label: t.close,
          onTap: hint.close,
          child: SizedBox(
            width: 28,
            height: 44,
            child: Center(child: PmIcon('x', size: 18, color: c.ink3)),
          ),
        ),
      ],
    );
  }
}
