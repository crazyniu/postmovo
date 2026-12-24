import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../plans/plans_data.dart';
import '../posts/posts_data.dart';
import 'account_data.dart';

/// The account: plan, channels and settings on one screen.
class AccountPage extends ConsumerWidget {
  const AccountPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t;
    final workspace = ref.watch(workspaceProvider).value,
        all = ref.watch(workspacesProvider).value ?? const [];
    final me = ref.watch(meProvider).value, plan = ref.watch(planProvider).value;
    final channels = ref.watch(channelsProvider).value;
    final waiting = workspace == null || !workspace.approves
        ? 0
        : ref.watch(reviewsProvider(workspace.id)).value?.length ?? 0;
    final name = workspace?.name ?? '';
    return PmPage(
      bar: const NavBar(close: true),
      gap: 14,
      padding: const EdgeInsets.fromLTRB(20, 0, 20, 24),
      onRefresh: () async {
        ref
          ..invalidate(workspacesProvider)
          ..invalidate(planProvider)
          ..invalidate(channelsProvider);
        await ref.read(planProvider.future);
      },
      children: [
        Row(
          spacing: 14,
          children: [
            Avatar(url: workspace?.avatar ?? '', name: name, size: 62),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    name,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.title.on(c.ink),
                  ),
                  Text(
                    me?.email ?? '',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.sub.on(c.ink3),
                  ),
                ],
              ),
            ),
            if (all.length > 1)
              Press(
                label: t.workspaces,
                onTap: () => showSheet<void>(context, (_) => const _Workspaces()),
                child: Container(
                  width: 44,
                  height: 44,
                  alignment: Alignment.center,
                  child: Container(
                    width: 38,
                    height: 38,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(shape: BoxShape.circle, color: c.fill),
                    child: const PmIcon('chevron-down', size: 18),
                  ),
                ),
              ),
          ],
        ),
        if (plan != null && plan.sold) PlanCard(plan),
        if (!(workspace?.reviewOnly ?? false))
          RowCard([
            PmRow(
              icon: 'plug',
              title: t.channels,
              value: channels == null ? null : '${channels.length}',
              chevron: true,
              onTap: () => context.push('/channels'),
            ),
            if (channels?.isNotEmpty ?? false)
              PmRow(
                icon: 'clock',
                title: t.postingTimes,
                onTap: () => context.push('/posting-times'),
              ),
            if (workspace?.approves ?? false)
              PmRow(
                icon: 'circle-check',
                title: t.approvals,
                end: waiting == 0
                    ? null
                    : Rise.pop(
                        order: 5,
                        child: Container(
                          constraints: const BoxConstraints(minWidth: 24),
                          height: 22,
                          padding: const EdgeInsets.symmetric(horizontal: 7),
                          alignment: Alignment.center,
                          decoration: BoxDecoration(
                            color: c.brand,
                            borderRadius: BorderRadius.circular(11),
                          ),
                          child: Text('$waiting', style: Ty.capS.on(Palette.onBrand)),
                        ),
                      ),
                chevron: true,
                onTap: () => context.push('/approvals'),
              ),
            PmRow(icon: 'sparkles', title: t.assistants, onTap: () => context.push('/assistants')),
          ]),
        RowCard([
          PmRow(
            icon: 'settings',
            title: t.settings,
            sub: t.settingsSub,
            onTap: () => context.push('/settings'),
          ),
          PmRow(icon: 'smile', title: t.help, onTap: () => _help(context)),
          PmRow(
            icon: 'log-out',
            title: t.signOut,
            chevron: false,
            onTap: () => _leave(context, ref),
          ),
        ]),
        Hint('globe', t.webOnly),
      ],
    );
  }

  void _help(BuildContext context) => showSheet<void>(
    context,
    (context) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(context.t.help),
        PmRow(
          icon: 'lightbulb',
          title: context.t.helpGuides,
          sub: context.t.helpGuidesSub,
          onTap: () =>
              launchUrl(Uri.parse('https://postmovo.com/docs/'), mode: LaunchMode.inAppBrowserView),
        ),
        PmRow(
          icon: 'mail',
          title: context.t.helpWrite,
          sub: 'support@postmovo.com',
          onTap: () => launchUrl(Uri.parse('mailto:support@postmovo.com')),
        ),
      ],
    ),
  );

  Future<void> _leave(BuildContext context, WidgetRef ref) async {
    final t = context.t;
    if (await confirm(
      context,
      title: t.signOutTitle,
      text: t.signOutText,
      yes: t.signOut,
      danger: false,
    )) {
      await ref.read(sessionProvider.notifier).signOut();
    }
  }
}

/// A quiet line with a small icon, for what is good to know.
class Hint extends StatelessWidget {
  const Hint(this.icon, this.text, {super.key});

  final String icon, text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(horizontal: 4),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 11,
      children: [
        Padding(
          padding: const EdgeInsets.only(top: 1),
          child: PmIcon(icon, size: 18, color: context.c.ink3),
        ),
        Expanded(child: Text(text, style: Ty.sub.on(context.c.ink3))),
      ],
    ),
  );
}

/// The plan in one glance: its name, how much is used, and the way to more.
class PlanCard extends StatelessWidget {
  const PlanCard(this.plan, {super.key});

  final Plan plan;

  @override
  Widget build(BuildContext context) {
    const white = Color(0xFFFFFFFF);
    final t = context.t, all = plan.channels, used = plan.used;
    final title = plan.none
        ? t.planNone
        : plan.onTrial
        ? t.planTrial(planName(plan.name), plan.trialDaysLeft)
        : plan.free
        ? t.planFree
        : t.planNamed(planName(plan.name));
    return Press(
      onTap: plan.given ? null : () => context.push('/plans'),
      child: Container(
        padding: const EdgeInsets.all(18),
        decoration: BoxDecoration(
          gradient: Palette.sky,
          borderRadius: BorderRadius.circular(Radii.l),
        ),
        child: Column(
          children: [
            Row(
              spacing: 12,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(title, style: Ty.head.on(white)),
                      Text(
                        all == null
                            ? t.channelCount(used)
                            : plan.locked.isNotEmpty
                            ? t.channelsOnLocked(plan.on, plan.locked.length)
                            : t.channelsUsed(used, all),
                        style: Ty.sub.on(white.withValues(alpha: .82)),
                      ),
                    ],
                  ),
                ),
                if (!plan.given)
                  Container(
                    height: 36,
                    padding: const EdgeInsets.symmetric(horizontal: 15),
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      color: white,
                      borderRadius: BorderRadius.circular(18),
                    ),
                    child: Text(
                      plan.subscribed ? t.yourPlan : t.seePlans,
                      style: Ty.subS.on(const Color(0xFF5120B8)),
                    ),
                  ),
              ],
            ),
            if (all != null && all <= 15) ...[
              const SizedBox(height: 14),
              Row(
                spacing: 5,
                children: [
                  for (var i = 0; i < all; i++)
                    Expanded(
                      // The used places fill up one after the other.
                      child: Once(
                        after: Duration(milliseconds: 200 + 60 * i),
                        duration: const Duration(milliseconds: 300),
                        builder: (_, t) => Container(
                          height: 6,
                          decoration: BoxDecoration(
                            color: white.withValues(alpha: i < used ? .28 + .72 * t : .28),
                            borderRadius: BorderRadius.circular(3),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _Workspaces extends ConsumerWidget {
  const _Workspaces();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, now = ref.watch(workspaceProvider).value?.id;
    final all = ref.watch(workspacesProvider).value ?? const [];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(t.workspaces),
        for (final w in all)
          Consumer(
            builder: (context, ref, _) {
              final waiting = w.approves ? ref.watch(reviewsProvider(w.id)).value?.length ?? 0 : 0;
              return PmRow(
                lead: Avatar(url: w.avatar, name: w.name, size: 44),
                title: w.name,
                sub: w.isOwner ? t.workspaceYours : t.workspaceHelp,
                end: w.id == now
                    ? const Tick(true)
                    : waiting > 0
                    ? Pill(t.waitingCount(waiting), color: c.warn, ground: c.warnSoft)
                    : const SizedBox.square(dimension: 24),
                onTap: () {
                  ref.read(sessionProvider.notifier).useWorkspace(w.id);
                  Navigator.of(context).pop();
                },
              );
            },
          ),
        const SizedBox(height: 10),
        Hint('globe', t.newWorkspaceHint),
      ],
    );
  }
}
