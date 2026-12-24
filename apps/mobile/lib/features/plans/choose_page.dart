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
class PlansPage extends ConsumerStatefulWidget {
  const PlansPage({super.key, this.network, this.sending = false});

  /// The network that was being added when there was no room.
  final String? network;

  /// Something is ready to go out and waits for a plan.
  final bool sending;

  @override
  ConsumerState<PlansPage> createState() => _PlansPageState();
}

class _PlansPageState extends ConsumerState<PlansPage> {
  /// A purchase runs its course. The plan runs before it is over, and the page must not turn into
  /// the other one under it.
  bool _buying = false;

  @override
  Widget build(BuildContext context) {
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
    return plan.subscribed && !_buying
        ? const YourPlanPage()
        : ChoosePlanPage(
            network: widget.network,
            sending: widget.sending,
            onBuying: (buying) => setState(() => _buying = buying),
          );
  }
}

/// Which plan, by month or year: the price and the places follow every tap.
class ChoosePlanPage extends ConsumerStatefulWidget {
  const ChoosePlanPage({super.key, this.network, this.sending = false, this.start, this.onBuying});

  final String? network;
  final bool sending;

  /// What is chosen first; the present plan when one is being changed.
  final Order? start;

  /// Told when a purchase begins, and when none came of it.
  final ValueChanged<bool>? onBuying;

  @override
  ConsumerState<ChoosePlanPage> createState() => _ChoosePlanPageState();
}

class _ChoosePlanPageState extends ConsumerState<ChoosePlanPage> {
  late Order _order = widget.start ?? _first();
  bool _busy = false;

  /// The smallest plan that holds what is here.
  Order _first() {
    final plan = ref.read(planProvider).value!;
    return fitting(plan.used + (widget.network == null ? 0 : 1), people: plan.people);
  }

  void _set(Order order) {
    HapticFeedback.selectionClick();
    setState(() => _order = order);
  }

  Future<void> _buy() async {
    setState(() => _busy = true);
    widget.onBuying?.call(true);
    final bought = await buy(context, ref, _order);
    if (!mounted) return;
    setState(() => _busy = false);
    if (!bought) return widget.onBuying?.call(false);
    // What waits goes out by itself, and shows then how it went.
    if (widget.sending) return context.pop();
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
    // The dearest plans by the year are above the store's highest price in some countries.
    final missing = !closed && prices != null && !prices.containsKey(_order.id);
    final free = closed ? 0 : freeDays(plan, prices?[_order.id]);
    final lost = plan.used - _order.channels, alone = plan.people > 1 && !_order.forTeams;
    // A smaller plan that waits can be taken back by choosing the present one.
    final same = widget.start != null && plan.next == null && plan.order == _order;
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
                            const SizedBox(height: 14),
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
                              '${abroad ? t.inDollars(usd(_order.price)) : t.channelCount(_order.channels)}${_order.yearly ? t.twoFree : ''}',
                              textAlign: TextAlign.center,
                              style: Ty.sub.on(_white.withValues(alpha: .82)),
                            ),
                            for (final warning in [
                              lost > 0 ? t.someLocked(lost) : null,
                              alone ? t.onePerson : null,
                            ])
                              Reveal(
                                child: warning == null
                                    ? null
                                    : Text(
                                        warning,
                                        textAlign: TextAlign.center,
                                        style: Ty.subS.on(Palette.skyTrail),
                                      ),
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
                          if (widget.sending && plan.canManage ||
                              plan.onTrial && !plan.subscribed && plan.trialEnds != null) ...[
                            Text(
                              widget.sending
                                  ? t.readyToSend
                                  : t.trialKeeps(context.dayMonth(plan.trialEnds!)),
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
                          for (final o in packages.keys.map((p) => _order.copyWith(plan: p))) ...[
                            _PlanChoice(
                              o,
                              holdsOf(context, o),
                              price: _foreign(prices, o) ?? usd(o.price),
                              on: o == _order,
                              onTap: () => _set(o),
                            ),
                            const SizedBox(height: 8),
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
                            free > 0
                                ? t.startFree(free)
                                : _order.yearly
                                ? t.getYearly(_order.name, price)
                                : t.getMonthly(_order.name, price),
                            busy: _busy,
                            onTap: plan.canManage && !same && !missing ? _buy : null,
                          ),
                          if (plan.cardlessTrial && plan.canManage)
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
                                : closed
                                ? t.storeSoon(storeName)
                                : missing
                                ? t.monthlyOnly(storeName, _order.name)
                                : _terms(price, free),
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

  /// What is paid from when on, and where it ends.
  String _terms(String price, int free) {
    final t = context.t, day = context.dayMonth(DateTime.now().plusDays(free));
    return switch ((free > 0, _order.yearly)) {
      (true, false) => t.thenMonthly(day, price, storeName),
      (true, true) => t.thenYearly(day, price, storeName),
      (false, false) => t.renewsMonthly(price, storeName),
      (false, true) => t.renewsYearly(price, storeName),
    };
  }
}

/// How large a plan is and whom it is for.
String holdsOf(BuildContext context, Order order) {
  final t = context.t, channels = t.channelCount(order.channels);
  return switch (order.plan) {
    'essentials' => t.essentialsHolds(channels),
    'team' => t.teamHolds(channels),
    _ => t.agencyHolds(channels),
  };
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
    final c = context.c, t = context.t, all = [for (final plan in packages.keys) Order(plan)];
    final rows = <(String, List<Object>)>[
      (t.channels, [for (final o in all) '${o.channels}']),
      (t.cmpX, [for (final o in all) count(o.xPosts)]),
      (t.cmpPosts, [for (final _ in all) t.noLimit]),
      (t.cmpPeople, [for (final o in all) o.forTeams ? t.noLimit : '1']),
      (t.approvals, [for (final o in all) o.forTeams]),
      (t.workspaces, [for (final o in all) o.forTeams ? t.several : '1']),
      // The server's limits.go has these two.
      (t.cmpMedia, const ['20 GB', '100 GB', '500 GB']),
      (t.cmpKeys, const ['3', '5', '10']),
      (t.assistants, [for (final _ in all) true]),
      (t.tabInsights, [for (final _ in all) true]),
      (t.cmpComments, [for (final _ in all) true]),
    ];
    Widget cell(Object v) => switch (v) {
      true => PmIcon('check', size: 18, color: c.ok),
      false => Text('–', style: Ty.sub.on(c.ink3)),
      _ => FittedBox(
        fit: BoxFit.scaleDown,
        child: Text('$v', style: Ty.subS.on(c.ink)),
      ),
    };
    Widget head(Order order) {
      final on = order.plan == _on;
      return Semantics(
        button: true,
        selected: on,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: () {
            HapticFeedback.selectionClick();
            setState(() => _on = order.plan);
          },
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              FittedBox(child: Text(order.name, style: Ty.capS.on(on ? c.brandText : c.ink))),
              Text(usd(order.price), style: Ty.head.on(on ? c.brandText : c.ink)),
              FittedBox(child: Text(t.perMonth, style: Ty.tiny.on(on ? c.brandText : c.ink2))),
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
            final col = box.maxWidth * .22, first = box.maxWidth - col * all.length;
            return Stack(
              children: [
                AnimatedPositionedDirectional(
                  duration: context.calm ? Duration.zero : Motion.push,
                  curve: Motion.glide,
                  start: first + col * all.indexWhere((o) => o.plan == _on),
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
                          for (final o in all) SizedBox(width: col, child: head(o)),
                        ],
                      ),
                    ),
                    for (final (name, values) in rows)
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
                            for (final v in values)
                              SizedBox(
                                width: col,
                                child: Center(
                                  child: Padding(
                                    padding: const EdgeInsets.symmetric(horizontal: 4),
                                    child: cell(v),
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
                          trial ? t.trialOn(name, plan.trialDaysLeft) : t.planOn(name),
                          style: Ty.big.on(_white),
                        ),
                      ),
                      const SizedBox(height: 6),
                      Text(
                        trial && plan.trialEnds != null
                            ? plan.subscribed
                                  ? t.freeUntilText(context.dayMonth(plan.trialEnds!), storeName)
                                  : t.trialOnText(context.dayMonth(plan.trialEnds!))
                            : t.planOnText(t.channelCount(plan.channels ?? plan.used)),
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
