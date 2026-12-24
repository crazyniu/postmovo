import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../account/account_data.dart';
import '../posts/posts_data.dart';
import 'plans_data.dart';
import 'store.dart';

/// Buys [order] in the phone's store and says how it went. True when the plan runs.
Future<bool> buy(BuildContext context, WidgetRef ref, Order order) async {
  final deal = await ref.read(cashierProvider).buy(order);
  if (!context.mounted) return false;
  if (deal == Deal.on) return true;
  if (deal == Deal.later) {
    final plan = ref.read(planProvider).value, line = plan == null ? null : nextLine(context, plan);
    if (line != null) {
      say(context, line);
      context.pop();
    }
    return false;
  }
  _tell(context, deal, ref.read(planProvider).value);
  return false;
}

/// Asks the store for what this person bought before, on this phone or another.
Future<void> restore(BuildContext context, WidgetRef ref) async {
  try {
    final deal = await ref.read(cashierProvider).restore();
    if (context.mounted) _tell(context, deal, ref.read(planProvider).value);
  } on ApiError catch (e) {
    if (context.mounted) say(context, troubleText(context, e), bad: true);
  }
}

/// Does [act]. When nothing goes out without a plan, the plans open, and once one runs the same
/// thing is done again.
Future<T> withPlan<T>(BuildContext context, WidgetRef ref, Future<T> Function() act) async {
  try {
    return await act();
  } on ApiError catch (e) {
    if (e.code != 'plan_required' || !context.mounted) rethrow;
    ref.invalidate(planProvider);
    await context.push('/plans?for=post');
    if (!context.mounted || (await ref.read(planProvider.future)).none) rethrow;
    return act();
  }
}

/// The smaller plan that waits, and from when.
String? nextLine(BuildContext context, Plan plan) => switch (plan.next) {
  null => null,
  (:final order, :final at) when order.plan == plan.name => context.t.nextMonthly(
    context.dayMonth(at),
  ),
  (:final order, :final at) => context.t.nextPlan(order.name, context.dayMonth(at)),
};

void _tell(BuildContext context, Deal deal, Plan? plan) {
  final t = context.t;
  final (text, bad) = switch (deal) {
    Deal.on || Deal.later || Deal.found => (t.planFound(planName(plan?.name ?? '')), false),
    Deal.confirming => (t.buyConfirming(storeName), false),
    Deal.pending => (t.buyPending(storeName), false),
    Deal.canceled => (t.buyCanceled, false),
    Deal.nothing => (t.nothingToRestore, false),
    Deal.closed => (t.storeSoon(storeName), false),
    Deal.elsewhere => (t.buyElsewhere(storeName), true),
    Deal.otherStore => (t.buyOtherStore, true),
    Deal.otherAccount => (t.buyOtherAccount(storeName), true),
    Deal.twice => (storeKey == 'app_store' ? t.buyTwiceApple : t.buyTwiceGoogle, true),
    Deal.test => (t.buyTest, true),
    Deal.notAllowed => (t.ownerBuys, true),
    Deal.failed => (t.buyFailed(storeName), true),
  };
  say(context, text, bad: bad);
}

/// Starts the trial. The person asks for it; it never starts by itself.
Future<bool> startTrial(BuildContext context, WidgetRef ref) async {
  try {
    final workspace = await ref.read(workspaceProvider.future);
    await ref.read(apiProvider).post('/workspaces/${workspace.id}/plan/trial');
    ref
      ..invalidate(planProvider)
      ..invalidate(channelsProvider);
    HapticFeedback.mediumImpact();
    return true;
  } on ApiError catch (e) {
    if (context.mounted) say(context, troubleText(context, e), bad: true);
    return false;
  }
}

/// The fourteen days with their first and last day, what they hold, and that no card is needed.
/// True when the person wants to go on with [network], which they were adding.
Future<bool> offerTrial(BuildContext context, WidgetRef ref, Plan plan, {String? network}) async {
  final started = await showSheet<bool>(context, (_) => _Trial(plan.trialDays));
  if (started != true || !context.mounted) return false;
  return await context.push<bool>('/plans/done', extra: network) ?? false;
}

class _Trial extends ConsumerStatefulWidget {
  const _Trial(this.days);

  final int days;

  @override
  ConsumerState<_Trial> createState() => _TrialState();
}

class _TrialState extends ConsumerState<_Trial> {
  bool _busy = false;

  Future<void> _start() async {
    setState(() => _busy = true);
    final started = await startTrial(context, ref);
    if (!mounted) return;
    setState(() => _busy = false);
    if (started) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, end = DateTime.now().add(Duration(days: widget.days));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: risen([
        const SizedBox(height: 14),
        Row(
          spacing: 6,
          children: [
            for (var i = 0; i < widget.days; i++)
              Expanded(
                child: Rise.pop(
                  order: i ~/ 2,
                  child: Container(
                    height: 8,
                    decoration: BoxDecoration(
                      color: i == 0
                          ? c.brand
                          : i == widget.days - 1
                          ? c.trail
                          : c.soft,
                      borderRadius: BorderRadius.circular(4),
                    ),
                  ),
                ),
              ),
          ],
        ),
        const SizedBox(height: 8),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(t.today, style: Ty.cap.on(c.ink2)),
            Text(context.dayMonth(end), style: Ty.cap.on(c.ink2)),
          ],
        ),
        const SizedBox(height: 22),
        Semantics(header: true, child: Text(t.trialTitle(widget.days), style: Ty.title.on(c.ink))),
        const SizedBox(height: 10),
        Gains([
          t.trialChannels(t.channelCount(const Order('team').channels)),
          t.trialPeople,
          t.noLimits,
        ]),
        const SizedBox(height: 12),
        Container(
          padding: const EdgeInsets.all(14),
          decoration: BoxDecoration(color: c.okSoft, borderRadius: BorderRadius.circular(Radii.m)),
          child: Row(
            spacing: 12,
            children: [
              PmIcon('shield-check', size: 20, color: c.ok),
              Expanded(child: Text(t.trialSafe, style: Ty.subM.on(c.ok))),
            ],
          ),
        ),
        const SizedBox(height: 28),
        BigButton(t.trialStart(widget.days), busy: _busy, onTap: _start),
        const SizedBox(height: 4),
        BigButton(t.notNow, kind: Kind.ghost, onTap: () => Navigator.of(context).pop()),
      ]),
    );
  }
}

/// What a plan gives, each with its tick.
class Gains extends StatelessWidget {
  const Gains(this.lines, {super.key});

  final List<String> lines;

  @override
  Widget build(BuildContext context) => Column(
    children: [
      for (final (i, line) in lines.indexed)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 6),
          child: Row(
            spacing: 10,
            children: [
              Rise.pop(
                order: 5 + i * 2,
                child: Container(
                  width: 24,
                  height: 24,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(shape: BoxShape.circle, color: context.c.soft),
                  child: PmIcon('check', size: 14, color: context.c.brandText),
                ),
              ),
              Expanded(child: Text(line, style: Ty.body.on(context.c.ink))),
            ],
          ),
        ),
    ],
  );
}

/// One channel more than the plan holds: the plan with room for it is named before anything else.
/// True when there is room now and [network] can be connected.
Future<bool> offerChannel(BuildContext context, WidgetRef ref, Plan plan, String network) async {
  final way = await showSheet<String>(context, (_) => _OneMore(plan, network));
  if (way == null || !context.mounted) return false;
  switch (way) {
    case 'trial':
      return offerTrial(context, ref, plan, network: network);
    case 'plans':
      return await context.push<bool>('/plans', extra: network) ?? false;
  }
  context.go('/posts');
  await context.push('/channels');
  return false;
}

class _OneMore extends ConsumerWidget {
  const _OneMore(this.plan, this.network);

  final Plan plan;
  final String network;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, name = networkName(network), places = plan.used + 1;
    final have = [
      for (final ch in ref.watch(channelsProvider).value ?? const []) ch.platform as String,
    ];
    final order = fitting(places, people: plan.people), paidOnly = !plan.full;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: risen([
        const SizedBox(height: 18),
        Center(
          child: MarkTrail(
            [...have.reversed.take(3).toList().reversed, network],
            color: c.trail,
            framed: true,
          ),
        ),
        const SizedBox(height: 26),
        Semantics(
          header: true,
          child: Text(
            paidOnly ? t.paidOnlyTitle(name) : t.oneMoreTitle(places),
            style: Ty.title.on(c.ink),
          ),
        ),
        const SizedBox(height: 6),
        Text(
          places > order.channels
              ? t.planFullText(plan.channels ?? plan.used)
              : t.planHolds(order.name, t.channelCount(order.channels), usd(order.price)),
          style: Ty.body.on(c.ink2),
        ),
        const SizedBox(height: 14),
        if (places <= order.channels)
          Gains([
            !plan.hasX && network != 'x' ? t.xToo : t.xEachMonth(count(order.xPosts)),
            if (order.forTeams && !plan.forTeams) t.trialPeople,
            if (plan.free) t.noLimits,
          ]),
        const SizedBox(height: 22),
        if (plan.cardlessTrial && plan.canManage) ...[
          BigButton(t.trialTitle(plan.trialDays), onTap: () => Navigator.of(context).pop('trial')),
          const SizedBox(height: 4),
          BigButton(t.seePlans, kind: Kind.ghost, onTap: () => Navigator.of(context).pop('plans')),
        ] else ...[
          BigButton(t.seePlans, onTap: () => Navigator.of(context).pop('plans')),
          const SizedBox(height: 4),
          if (paidOnly)
            BigButton(t.notNow, kind: Kind.ghost, onTap: () => Navigator.of(context).pop())
          else
            BigButton(
              t.swapChannel,
              kind: Kind.ghost,
              onTap: () => Navigator.of(context).pop('swap'),
            ),
        ],
      ]),
    );
  }
}

/// Networks in a row on the trail of the plane; the last one is what this is about.
class MarkTrail extends StatelessWidget {
  const MarkTrail(
    this.marks, {
    super.key,
    required this.color,
    this.framed = false,
    this.free = 0,
    this.more = 0,
  });

  final List<String> marks;
  final Color color;

  /// A frame around the last mark.
  final bool framed;

  /// Places that are paid for and still empty, and how many more there are than shown.
  final int free, more;

  @override
  Widget build(BuildContext context) {
    final count = marks.length + free + (more > 0 ? 1 : 0),
        width = count * 50.0 + (count - 1) * 20 + 28;
    Widget plate(Widget? child) => Container(
      width: 50,
      height: 50,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: const Color(0x24FFFFFF),
        borderRadius: BorderRadius.circular(15),
        border: Border.all(color: const Color(0x47FFFFFF), width: 1.5),
      ),
      child: child,
    );
    return FittedBox(
      fit: BoxFit.scaleDown,
      child: SizedBox(
        width: width,
        height: 72,
        child: CustomPaint(
          painter: _Swing(color),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            spacing: 20,
            children: [
              for (final (i, m) in marks.indexed)
                _Pop(
                  key: ValueKey('$i$m'),
                  child: framed && i == marks.length - 1
                      ? OverflowBox(
                          maxWidth: 64,
                          maxHeight: 64,
                          child: Container(
                            padding: const EdgeInsets.all(5.5),
                            decoration: BoxDecoration(
                              color: context.c.raised,
                              borderRadius: BorderRadius.circular(21),
                              border: Border.all(color: context.c.brand, width: 2.5),
                            ),
                            child: NetworkMark(m, size: 48),
                          ),
                        )
                      : NetworkMark(m, size: 50),
                ),
              for (var i = 0; i < free; i++) _Pop(key: ValueKey('free$i'), child: plate(null)),
              if (more > 0)
                _Pop(
                  key: const ValueKey('more'),
                  child: plate(Text('+$more', style: Ty.subS.on(Palette.onBrand))),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// A mark springs in when its place is added.
class _Pop extends StatelessWidget {
  const _Pop({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder(
    tween: Tween(begin: context.calm ? 1.0 : .4, end: 1.0),
    duration: const Duration(milliseconds: 380),
    curve: Motion.spring,
    builder: (_, v, child) => Transform.scale(scale: v, child: child),
    child: SizedBox.square(dimension: 50, child: child),
  );
}

class _Swing extends CustomPainter {
  const _Swing(this.color);

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final pen = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2.5
      ..strokeCap = StrokeCap.round;
    final w = size.width, h = size.height;
    final line = Path()
      ..moveTo(4, h * .3)
      ..cubicTo(w * .22, h * -.02, w * .32, h * .34, w * .5, h * .36)
      ..cubicTo(w * .66, h * .38, w * .76, h * -.12, w - 4, h * .2);
    for (final m in line.computeMetrics()) {
      for (var at = 0.0; at < m.length; at += 14) {
        canvas.drawPath(m.extractPath(at, at + 6), pen);
      }
    }
  }

  @override
  bool shouldRepaint(_Swing old) => old.color != color;
}
