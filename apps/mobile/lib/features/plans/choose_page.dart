import 'package:flutter/services.dart';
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
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../posts/posts_data.dart';
import 'buy.dart';
import 'plans_data.dart';
import 'products.dart';
import 'store.dart';
import 'store_door.dart';
import 'your_plan_page.dart';

const _white = Color(0xFFFFFFFF);

/// What is paid for, or the choice of a plan when nothing is.
class PlansPage extends ConsumerWidget {
  const PlansPage({super.key, this.network});

  /// The network that was being added when there was no room.
  final String? network;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(planProvider), plan = state.value;
    if (plan == null) {
      return PmPage(
        bar: const NavBar(close: true),
        children: [
          if (state.hasError)
            TroubleBox(state.error!, onRetry: () => ref.invalidate(planProvider))
          else
            const Skeleton([240, 90, 90]),
        ],
      );
    }
    return plan.subscribed ? const YourPlanPage() : ChoosePlanPage(network: network);
  }
}

/// How many channels, by month or year, and which plan: the price follows every tap.
class ChoosePlanPage extends ConsumerStatefulWidget {
  const ChoosePlanPage({super.key, this.network, this.start});

  final String? network;

  /// What is chosen first; the present plan when one is being changed.
  final Order? start;

  @override
  ConsumerState<ChoosePlanPage> createState() => _ChoosePlanPageState();
}

class _ChoosePlanPageState extends ConsumerState<ChoosePlanPage> {
  late Order _order = widget.start ?? _first();
  bool _busy = false;

  Order _first() {
    final plan = ref.read(planProvider).value!;
    return Order(
      plan.onTrial ? 'team' : 'essentials',
      (plan.used + (widget.network == null ? 0 : 1)).clamp(1, mostChannels),
    );
  }

  void _set(Order order) {
    HapticFeedback.selectionClick();
    setState(() => _order = order);
  }

  Future<void> _buy() async {
    setState(() => _busy = true);
    final bought = await buy(context, ref, _order);
    if (!mounted) return;
    setState(() => _busy = false);
    if (!bought) return;
    final goOn = await context.push<bool>('/plans/done', extra: widget.network);
    if (mounted) context.pop(goOn);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, plan = ref.watch(planProvider).value;
    if (plan == null) return const Scaffold();
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[];
    final marks = [
      for (final ch in channels) ch.platform,
      ?widget.network,
    ].take(_order.channels).toList();
    final crowded = _order.channels > 6, shown = crowded ? marks.take(5).toList() : marks;
    final prices = ref.watch(pricesProvider).value;
    final foreign = _foreign(prices, _order), price = foreign ?? usd(_order.price);
    final abroad = foreign != null && prices?[_order.id]?.currency != 'USD';
    final closed = prices != null && (prices.isEmpty || !plan.openStores.contains(storeKey));
    final most = mostSold(_order, prices?.keys ?? const []), sold = _order.channels <= most;
    final lost = plan.used - _order.channels;
    final same =
        widget.start != null &&
        // A smaller plan that waits can be taken back by choosing the present one.
        plan.next == null &&
        plan.order?.price == _order.price &&
        plan.name == _order.plan &&
        plan.yearly == _order.yearly;
    return AnnotatedRegion(
      value: SystemUiOverlayStyle.light,
      child: Scaffold(
        body: DecoratedBox(
          decoration: const BoxDecoration(gradient: Palette.sky),
          child: CustomScrollView(
            physics: const ClampingScrollPhysics(),
            slivers: [
              SliverFillRemaining(
                hasScrollBody: false,
                child: Column(
                  children: [
                    SafeArea(
                      bottom: false,
                      child: SizedBox(
                        height: 56,
                        child: Padding(
                          padding: const EdgeInsets.symmetric(horizontal: 16),
                          child: Row(
                            mainAxisAlignment: MainAxisAlignment.spaceBetween,
                            children: [
                              RoundButton(
                                'x',
                                label: t.close,
                                glass: true,
                                onTap: () => Navigator.of(context).maybePop(),
                              ),
                              TextAction(
                                t.restore,
                                color: _white,
                                onTap: () => restore(context, ref),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                    Expanded(
                      child: Padding(
                        padding: const EdgeInsets.fromLTRB(20, 4, 20, 20),
                        child: Column(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            SizedBox(
                              height: 72,
                              child: MarkTrail(
                                shown,
                                color: Palette.skyTrail,
                                free: (crowded ? 5 : _order.channels) - shown.length,
                                more: crowded ? _order.channels - 5 : 0,
                              ),
                            ),
                            const SizedBox(height: 10),
                            Row(
                              mainAxisAlignment: MainAxisAlignment.center,
                              children: [
                                _step('minus', t.fewerChannels, -1),
                                SizedBox(
                                  width: 132,
                                  child: Words(
                                    _order.channels,
                                    align: Alignment.center,
                                    child: Text(
                                      t.channelCount(_order.channels),
                                      textAlign: TextAlign.center,
                                      style: Ty.head.on(_white),
                                    ),
                                  ),
                                ),
                                _step('plus', t.moreChannels, 1),
                              ],
                            ),
                            const SizedBox(height: 10),
                            Semantics(
                              label: _order.yearly ? t.aYear(price) : t.aMonth(price),
                              excludeSemantics: true,
                              child: Row(
                                mainAxisAlignment: MainAxisAlignment.center,
                                crossAxisAlignment: CrossAxisAlignment.baseline,
                                textBaseline: TextBaseline.alphabetic,
                                spacing: 8,
                                children: [
                                  if (foreign != null)
                                    Flexible(
                                      child: FittedBox(
                                        fit: BoxFit.scaleDown,
                                        child: Text(foreign, style: Ty.num.on(_white)),
                                      ),
                                    )
                                  else
                                    TweenAnimationBuilder(
                                      tween: Tween(end: _order.price.toDouble()),
                                      duration: context.calm ? Duration.zero : Motion.push,
                                      curve: Motion.settle,
                                      builder: (_, v, _) =>
                                          Text(usd(v.round()), style: Ty.num.on(_white)),
                                    ),
                                  Text(
                                    _order.yearly ? t.perYear : t.perMonth,
                                    style: Ty.body.on(_white.withValues(alpha: .8)),
                                  ),
                                ],
                              ),
                            ),
                            const SizedBox(height: 2),
                            Text(
                              '${abroad ? t.inDollars(usd(_order.price)) : '${t.channelCount(_order.channels)} × ${usd(_order.each)}'}${_order.yearly ? t.twoFree : ''}',
                              textAlign: TextAlign.center,
                              style: Ty.sub.on(_white.withValues(alpha: .82)),
                            ),
                            Reveal(
                              child: lost > 0
                                  ? Text(t.someLocked(lost), style: Ty.subS.on(Palette.skyTrail))
                                  : null,
                            ),
                          ],
                        ),
                      ),
                    ),
                    Container(
                      width: double.infinity,
                      decoration: BoxDecoration(
                        color: c.raised,
                        borderRadius: const BorderRadius.vertical(
                          top: Radius.circular(Radii.sheet),
                        ),
                      ),
                      padding: EdgeInsets.fromLTRB(
                        20,
                        20,
                        20,
                        10 + MediaQuery.paddingOf(context).bottom,
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          if (plan.onTrial && plan.trialEnds != null) ...[
                            Text(
                              t.trialKeeps(context.dayMonth(plan.trialEnds!)),
                              textAlign: TextAlign.center,
                              style: Ty.subM.on(c.ink2),
                            ),
                            const SizedBox(height: 14),
                          ],
                          Segments(
                            [t.monthly, t.yearlyFree],
                            index: _order.yearly ? 1 : 0,
                            onChanged: (i) =>
                                setState(() => _order = _order.copyWith(yearly: i == 1)),
                          ),
                          const SizedBox(height: 12),
                          for (final (name, holds) in [
                            ('essentials', t.essentialsHolds),
                            ('team', t.teamHolds),
                          ]) ...[
                            _PlanChoice(
                              _order.copyWith(plan: name),
                              holds,
                              price:
                                  _foreign(prices, _order.copyWith(plan: name)) ??
                                  usd(_order.copyWith(plan: name).price),
                              on: _order.plan == name,
                              onTap: () => _set(_order.copyWith(plan: name)),
                            ),
                            const SizedBox(height: 10),
                          ],
                          Center(
                            child: TextAction(
                              t.comparePlans,
                              chevron: true,
                              onTap: () async {
                                final picked = await context.push<String>(
                                  '/plans/compare',
                                  extra: _order.plan,
                                );
                                if (picked != null && mounted) _set(_order.copyWith(plan: picked));
                              },
                            ),
                          ),
                          BigButton(
                            _order.yearly
                                ? t.getYearly(_order.name, price)
                                : t.getMonthly(_order.name, price),
                            busy: _busy,
                            onTap: plan.canManage && !same && sold ? _buy : null,
                          ),
                          if (plan.trialOpen && plan.canManage)
                            Center(
                              child: TextAction(
                                t.trialFirst(plan.trialDays),
                                style: Ty.bodyS,
                                onTap: () async {
                                  final goOn = await offerTrial(
                                    context,
                                    ref,
                                    plan,
                                    network: widget.network,
                                  );
                                  if (context.mounted &&
                                      (ref.read(planProvider).value?.onTrial ?? false)) {
                                    context.pop(goOn);
                                  }
                                },
                              ),
                            )
                          else
                            const SizedBox(height: 12),
                          Text(
                            !plan.canManage
                                ? t.ownerBuys
                                : !sold
                                ? t.yearlyMost(most, mostChannels)
                                : closed
                                ? t.storeSoon(storeName)
                                : _order.yearly
                                ? t.renewsYearly(price, storeName)
                                : t.renewsMonthly(price, storeName),
                            textAlign: TextAlign.center,
                            style: Ty.cap.on(c.ink2),
                          ),
                          const _Legal(),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _step(String icon, String label, int by) {
    final next = _order.channels + by;
    // One that is too dear by the year can still be made smaller.
    final here = ref.watch(pricesProvider).value?.keys ?? const <String>[];
    final open = by < 0 ? next >= 1 : next <= mostSold(_order, here);
    return Opacity(
      opacity: open ? 1 : .4,
      child: RoundButton(
        icon,
        label: label,
        glass: true,
        onTap: open ? () => _set(_order.copyWith(channels: next)) : null,
      ),
    );
  }
}

/// The store's own price where it is not the one in US dollars.
String? _foreign(Map<String, Price>? prices, Order order) {
  final price = prices?[order.id];
  return price == null || price.currency == 'USD' && price.amount == order.price
      ? null
      : price.text;
}

class _PlanChoice extends StatelessWidget {
  const _PlanChoice(
    this.order,
    this.holds, {
    required this.price,
    required this.on,
    required this.onTap,
  });

  final Order order;
  final String holds, price;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return Semantics(
      selected: on,
      child: Press(
        onTap: onTap,
        child: AnimatedContainer(
          duration: Motion.tab,
          // The frame grows inwards, so that nothing around it moves.
          padding: EdgeInsets.symmetric(horizontal: on ? 14 : 15, vertical: on ? 13 : 14),
          decoration: BoxDecoration(
            color: on ? c.soft : null,
            borderRadius: BorderRadius.circular(Radii.m + 2),
            border: Border.all(color: on ? c.brand : c.line, width: on ? 2.5 : 1.5),
          ),
          child: Row(
            spacing: 12,
            children: [
              Tick(on),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(order.name, style: Ty.head.on(c.ink)),
                    Text(holds, style: Ty.sub.on(c.ink2)),
                  ],
                ),
              ),
              Column(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  Words(
                    price,
                    align: AlignmentDirectional.centerEnd,
                    child: Text(price, style: Ty.head.on(c.ink)),
                  ),
                  Text(order.yearly ? t.perYear : t.perMonth, style: Ty.cap.on(c.ink2)),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Legal extends StatelessWidget {
  const _Legal();

  @override
  Widget build(BuildContext context) {
    Widget link(String text, String page) => TextAction(
      text,
      style: Ty.cap,
      color: context.c.ink2,
      onTap: () =>
          launchUrl(Uri.parse('https://postmovo.com/$page'), mode: LaunchMode.inAppBrowserView),
    );
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        link(context.t.terms, 'terms'),
        Text('·', style: Ty.cap.on(context.c.ink2)),
        link(context.t.privacyPolicy, 'privacy'),
      ],
    );
  }
}

/// The three plans side by side, only with what a buyer compares.
class ComparePage extends StatefulWidget {
  const ComparePage({super.key, required this.first});

  final String first;

  @override
  State<ComparePage> createState() => _ComparePageState();
}

class _ComparePageState extends State<ComparePage> {
  late String _on = widget.first;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, team = _on == 'team';
    final rows = <(String, Object, Object, Object)>[
      (t.channels, '3', t.youPick, t.youPick),
      ('X', false, true, true),
      (t.cmpPosts, t.tenEach, t.noLimit, t.noLimit),
      (t.cmpThreads, '1', t.noLimit, t.noLimit),
      (t.tabIdeas, '100', t.noLimit, t.noLimit),
      (t.cmpGroups, false, true, true),
      (t.cmpPeople, '1', '1', t.noLimit),
      (t.approvals, false, false, true),
      (t.workspaces, '1', '1', t.several),
      (t.tabInsights, true, true, true),
      (t.cmpComments, true, true, true),
    ];
    Widget cell(Object v, bool paid) => switch (v) {
      true => PmIcon('check', size: 18, color: c.ok),
      false => Text('–', style: Ty.sub.on(c.ink3)),
      _ => FittedBox(
        fit: BoxFit.scaleDown,
        child: Text('$v', style: (paid ? Ty.subS : Ty.sub).on(paid ? c.ink : c.ink2)),
      ),
    };
    Widget head(String name, String price, String? plan) {
      final on = plan == _on;
      return Semantics(
        button: plan != null,
        selected: on,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: plan == null
              ? null
              : () {
                  HapticFeedback.selectionClick();
                  setState(() => _on = plan);
                },
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              FittedBox(child: Text(name, style: Ty.capS.on(on ? c.brandText : c.ink))),
              Text(price, style: Ty.head.on(on ? c.brandText : c.ink)),
              FittedBox(
                child: Text(
                  plan == null ? '' : t.perChannel,
                  style: Ty.tiny.on(on ? c.brandText : c.ink2),
                ),
              ),
            ],
          ),
        ),
      );
    }

    return PmPage(
      bar: NavBar(title: t.comparePlans),
      foot: BigButton(t.getPlan(planName(_on)), onTap: () => context.pop(_on)),
      children: [
        LayoutBuilder(
          builder: (context, box) {
            final col = box.maxWidth * .215, first = box.maxWidth - col * 3;
            return Stack(
              children: [
                AnimatedPositionedDirectional(
                  duration: context.calm ? Duration.zero : Motion.push,
                  curve: Motion.glide,
                  start: first + col * (team ? 2 : 1),
                  top: 0,
                  bottom: 0,
                  width: col,
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      color: c.soft,
                      borderRadius: BorderRadius.circular(Radii.m),
                    ),
                  ),
                ),
                Column(
                  children: [
                    SizedBox(
                      height: 74,
                      child: Row(
                        children: [
                          SizedBox(width: first),
                          SizedBox(width: col, child: head('Free', usd(0), null)),
                          SizedBox(
                            width: col,
                            child: head(
                              'Essentials',
                              usd(const Order('essentials', 1).price),
                              'essentials',
                            ),
                          ),
                          SizedBox(
                            width: col,
                            child: head('Team', usd(const Order('team', 1).price), 'team'),
                          ),
                        ],
                      ),
                    ),
                    for (final (name, free, essentials, own) in rows)
                      Container(
                        constraints: const BoxConstraints(minHeight: 43),
                        decoration: BoxDecoration(
                          border: Border(top: BorderSide(color: c.line)),
                        ),
                        child: Row(
                          children: [
                            SizedBox(
                              width: first,
                              child: Padding(
                                padding: const EdgeInsetsDirectional.only(
                                  end: 6,
                                  top: 6,
                                  bottom: 6,
                                ),
                                child: Text(name, style: Ty.subM.on(c.ink)),
                              ),
                            ),
                            for (final (v, paid) in [
                              (free, false),
                              (essentials, true),
                              (own, true),
                            ])
                              SizedBox(
                                width: col,
                                child: Center(
                                  child: Padding(
                                    padding: const EdgeInsets.symmetric(horizontal: 4),
                                    child: cell(v, paid),
                                  ),
                                ),
                              ),
                          ],
                        ),
                      ),
                  ],
                ),
              ],
            );
          },
        ),
      ],
    );
  }
}

/// The plan runs. Then on with what was interrupted.
class PlanDonePage extends ConsumerStatefulWidget {
  const PlanDonePage({super.key, this.network});

  final String? network;

  @override
  ConsumerState<PlanDonePage> createState() => _PlanDonePageState();
}

class _PlanDonePageState extends ConsumerState<PlanDonePage> {
  @override
  Widget build(BuildContext context) {
    final t = context.t, plan = ref.watch(planProvider).value, network = widget.network;
    final trial = plan?.onTrial ?? false, name = planName(plan?.name ?? '');
    return AnnotatedRegion(
      value: SystemUiOverlayStyle.light,
      child: Scaffold(
        body: DecoratedBox(
          decoration: const BoxDecoration(gradient: Palette.sky),
          child: SafeArea(
            minimum: const EdgeInsets.only(bottom: 16),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Expanded(
                    child: Flight(
                      plane: 112,
                      width: 4,
                      duration: const Duration(milliseconds: 1700),
                      // Up, one loop, and off to the right.
                      path: (s) {
                        final w = s.width, h = s.height;
                        return Path()
                          ..moveTo(w * .03, h * .86)
                          ..cubicTo(w * -.02, h * .3, w * .45, h * .16, w * .62, h * .42)
                          ..cubicTo(w * .74, h * .62, w * .6, h * .82, w * .45, h * .76)
                          ..cubicTo(w * .28, h * .68, w * .34, h * .42, w * .56, h * .38)
                          ..cubicTo(w * .66, h * .36, w * .72, h * .35, w * .8, h * .32);
                      },
                      onDone: HapticFeedback.heavyImpact,
                    ),
                  ),
                  if (plan != null)
                    ...risen(from: 7, [
                      FittedBox(
                        fit: BoxFit.scaleDown,
                        alignment: AlignmentDirectional.centerStart,
                        child: Text(
                          trial ? t.trialOn(plan.trialDays) : t.planOn(name),
                          style: Ty.big.on(_white),
                        ),
                      ),
                      const SizedBox(height: 6),
                      Text(
                        trial && plan.trialEnds != null
                            ? t.trialOnText(context.dayMonth(plan.trialEnds!))
                            : t.planOnText(t.channelCount(plan.paid)),
                        style: Ty.body.on(_white.withValues(alpha: .8)),
                      ),
                    ]),
                  const SizedBox(height: 28),
                  if (network != null) ...[
                    Container(
                      padding: const EdgeInsets.all(14),
                      decoration: BoxDecoration(
                        color: const Color(0x24FFFFFF),
                        borderRadius: BorderRadius.circular(Radii.l),
                      ),
                      child: Row(
                        spacing: 12,
                        children: [
                          NetworkMark(network, size: 44),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  t.wereAdding(networkName(network)),
                                  style: Ty.bodyS.on(_white),
                                ),
                                Text(t.aboutMinute, style: Ty.sub.on(_white.withValues(alpha: .8))),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(height: 28),
                    BigButton(
                      t.connectTo(networkName(network)),
                      kind: Kind.white,
                      onTap: () => context.pop(true),
                    ),
                    Center(
                      child: TextAction(
                        t.later,
                        style: Ty.bodyS,
                        color: _white,
                        onTap: () => context.pop(false),
                      ),
                    ),
                  ] else
                    BigButton(t.done, kind: Kind.white, onTap: () => context.pop(false)),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
