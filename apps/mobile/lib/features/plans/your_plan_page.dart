import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/days.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../posts/posts_data.dart';
import 'buy.dart';
import 'plans_data.dart';
import 'store.dart';

/// Where the store keeps its subscriptions: payment, receipts and the way out.
Future<void> openStore(String? store) => launchUrl(
  Uri.parse(
    store == 'app_store'
        ? 'https://apps.apple.com/account/subscriptions'
        : 'https://play.google.com/store/account/subscriptions?package=com.postmovo.app',
  ),
  mode: LaunchMode.externalApplication,
);

/// What is paid for, until when, and how to change it. A plan is changed where it was bought.
class YourPlanPage extends ConsumerWidget {
  const YourPlanPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, plan = ref.watch(planProvider).value;
    if (plan == null) return const Scaffold();
    final order = plan.order, here = storeKey == plan.store, ends = plan.ends;
    final day = plan.renews == null ? '' : context.dayMonth(plan.renews!);
    void change(Order start) => context.push('/plans/change', extra: start);
    return PmPage(
      bar: NavBar(title: t.yourPlan, close: true),
      gap: 14,
      onRefresh: () => ref.refresh(planProvider.future),
      children: [
        _PlanHead(plan),
        if (plan.pastDue)
          PmCard(
            color: c.warnSoft,
            onTap: () => context.push('/plans/payment'),
            child: Row(
              spacing: 12,
              children: [
                PmIcon('credit-card', size: 20, color: c.warn),
                Expanded(child: Text(t.paymentFailed, style: Ty.subS.on(c.warn))),
                PmIcon('chevron-right', size: 16, color: c.warn, flip: true),
              ],
            ),
          ),
        if (!here)
          PmCard(
            padding: const EdgeInsets.all(20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 4,
              children: [
                Text(switch (plan.store) {
                  'app_store' => t.boughtIn('App Store'),
                  'google_play' => t.boughtIn('Google Play'),
                  _ => t.boughtOnWeb,
                }, style: Ty.bodyS.on(c.ink)),
                Text(
                  plan.store == 'paddle' ? t.boughtOnWebText : t.boughtElsewhereText,
                  style: Ty.sub.on(c.ink2),
                ),
              ],
            ),
          )
        else if (plan.canManage && order != null && ends == null && !plan.pastDue) ...[
          if (!order.yearly)
            PmCard(
              color: c.okSoft,
              child: Row(
                spacing: 12,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(t.paySave(usd(order.price * 2)), style: Ty.bodyS.on(c.ok)),
                        Text(
                          t.payInstead(
                            usd(order.copyWith(yearly: true).price),
                            usd(order.price * 12),
                          ),
                          style: Ty.sub.on(c.ink2),
                        ),
                      ],
                    ),
                  ),
                  SmallButton(
                    t.switchTo,
                    kind: Kind.solid,
                    onTap: () => change(order.copyWith(yearly: true)),
                  ),
                ],
              ),
            ),
          RowCard([
            PmRow(
              icon: 'plus',
              title: t.changeChannels,
              sub: order.yearly ? t.eachYear(usd(order.each)) : t.eachMonth(usd(order.each)),
              onTap: () => change(order),
            ),
            if (order.plan != 'team')
              PmRow(
                icon: 'users',
                title: t.moveToTeam,
                sub: t.teamHolds,
                onTap: () => change(order.copyWith(plan: 'team')),
              ),
          ]),
        ],
        if (here)
          RowCard([
            PmRow(
              icon: 'credit-card',
              title: t.paymentReceipts,
              sub: t.inYourStore(storeName),
              onTap: () => openStore(plan.store),
            ),
            PmRow(
              icon: 'refresh-cw',
              title: t.restorePurchases,
              chevron: false,
              onTap: () => restore(context, ref),
            ),
            if (ends == null)
              PmRow(
                icon: 'x',
                title: t.cancelPlan,
                sub: day.isEmpty ? null : t.worksUntil(day),
                onTap: () => openStore(plan.store),
              ),
          ])
        else
          RowCard([
            PmRow(
              icon: 'refresh-cw',
              title: t.checkAgain,
              sub: t.checkAgainSub,
              onTap: () async {
                ref.invalidate(planProvider);
                await ref.read(planProvider.future);
                if (context.mounted) say(context, t.upToDate);
              },
            ),
          ]),
      ],
    );
  }
}

class _PlanHead extends ConsumerWidget {
  const _PlanHead(this.plan);

  final Plan plan;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    const white = Color(0xFFFFFFFF);
    final t = context.t, order = plan.order;
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[];
    final line =
        nextLine(context, plan) ??
        (plan.ends != null
            ? t.endsOn(context.dayMonth(plan.ends!))
            : plan.pastDue || plan.renews == null
            ? ''
            : t.renewsOn(context.dayMonth(plan.renews!)));
    return Container(
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        gradient: Palette.sky,
        borderRadius: BorderRadius.circular(Radii.l),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 16,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Words(plan.name, child: Text(planName(plan.name), style: Ty.title.on(white))),
                    if (line.isNotEmpty)
                      Words(
                        line,
                        child: Text(line, style: Ty.sub.on(white.withValues(alpha: .82))),
                      ),
                  ],
                ),
              ),
              if (order != null)
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Words(
                      order.price,
                      align: AlignmentDirectional.centerEnd,
                      child: Text(usd(order.price), style: Ty.numS.on(white)),
                    ),
                    Text(
                      order.yearly ? t.perYear : t.perMonth,
                      style: Ty.cap.on(white.withValues(alpha: .82)),
                    ),
                  ],
                ),
            ],
          ),
          Row(
            spacing: 12,
            children: [
              Expanded(
                child: NetworkRow([for (final ch in channels.take(12)) ch.platform], size: 36),
              ),
              Text(
                plan.channels == null
                    ? t.channelCount(plan.used)
                    : t.ofUsed(plan.used, plan.channels!),
                style: Ty.subS.on(white),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// The renewal did not go through: what still works, and where to put it right.
class PaymentFailedPage extends ConsumerWidget {
  const PaymentFailedPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, plan = ref.watch(planProvider).value;
    final planned = (ref.watch(queuedProvider).value ?? const {}).values.fold(0, (a, b) => a + b);
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[], store = plan?.store;
    final here = store == storeKey, over = channels.length - 3;
    Widget line(String icon, Color color, String text) => Row(
      spacing: 11,
      children: [
        PmIcon(icon, size: 18, color: color),
        Expanded(child: Text(text, style: Ty.sub.on(c.ink))),
      ],
    );
    return PmPage(
      bar: const NavBar(close: true),
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 4,
        children: [
          if (here) BigButton(t.updatePayment, onTap: () => openStore(store)),
          BigButton(
            here ? t.later : t.gotIt,
            kind: here ? Kind.ghost : Kind.primary,
            onTap: () => context.pop(),
          ),
        ],
      ),
      children: [
        const SizedBox(height: 16),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: Rise.pop(
            child: Container(
              width: 84,
              height: 84,
              alignment: Alignment.center,
              decoration: BoxDecoration(shape: BoxShape.circle, color: c.warnSoft),
              child: PmIcon('credit-card', size: 38, color: c.warn),
            ),
          ),
        ),
        Semantics(header: true, child: Text(t.paymentFailed, style: Ty.large.on(c.ink))),
        Text(
          here
              ? t.paymentFailedText(storeName)
              : store == 'paddle'
              ? t.paymentFailedWeb
              : t.paymentFailedText(store == 'app_store' ? 'App Store' : 'Google Play'),
          style: Ty.body.on(c.ink2),
        ),
        const SizedBox(height: 8),
        PmCard(
          child: Column(
            spacing: 14,
            children: [
              line('check', c.ok, planned > 0 ? t.stillGoOut(planned) : t.stillWorks),
              if (over > 0) line('lock', c.ink2, t.thenLocked(over)),
            ],
          ),
        ),
      ],
    );
  }
}

/// Back on Free: which channels go on, which wait, and what brings them back.
class TrialEndedPage extends ConsumerWidget {
  const TrialEndedPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, plan = ref.watch(planProvider).value;
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[];
    if (plan == null) return const Scaffold();
    final locked = plan.locked, all = channels.length;
    final sorted = [
      ...channels.where((ch) => !locked.contains(ch.id)),
      ...channels.where((ch) => locked.contains(ch.id)),
    ];
    final order = all >= 1 && all <= mostChannels ? Order('essentials', all) : null;
    return PmPage(
      bar: const NavBar(close: true),
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 4,
        children: [
          BigButton(
            order == null || locked.isEmpty ? t.seePlans : t.unlockAll(all, usd(order.price)),
            onTap: () => context.pushReplacement('/plans'),
          ),
          BigButton(t.stayFree, kind: Kind.ghost, onTap: () => context.pop()),
        ],
      ),
      children: [
        Semantics(header: true, child: Text(t.trialEnded, style: Ty.large.on(c.ink))),
        Text(
          locked.isEmpty
              ? t.trialEndedText
              : t.trialEndedLocked(all - locked.length, locked.length),
          style: Ty.body.on(c.ink2),
        ),
        RowCard(inset: 0, [
          for (final (i, ch) in sorted.indexed)
            Opacity(
              opacity: locked.contains(ch.id) ? .6 : 1,
              child: PmRow(
                lead: Avatar(url: ch.avatar, name: ch.name, platform: ch.platform, size: 42),
                title: ch.name,
                end: locked.contains(ch.id)
                    ? Rise.pop(
                        order: i + 3,
                        child: PmIcon('lock', size: 18, color: c.ink2),
                      )
                    : Row(
                        mainAxisSize: MainAxisSize.min,
                        spacing: 5,
                        children: [
                          PmIcon('check', size: 16, color: c.ok),
                          Text(t.isOn, style: Ty.subS.on(c.ok)),
                        ],
                      ),
              ),
            ),
        ]),
      ],
    );
  }
}
