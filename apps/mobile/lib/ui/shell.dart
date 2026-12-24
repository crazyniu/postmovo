import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../core/session.dart';
import '../features/account/account_data.dart';
import '../features/account/approvals_page.dart';
import '../features/compose/new_sheet.dart';
import 'controls.dart';
import 'marks.dart';
import 'motion.dart';
import 'tokens.dart';

/// How much the floating bar covers at the foot of a tab.
double barSpace(BuildContext context) => 82 + MediaQuery.viewPaddingOf(context).bottom;

/// The four places with the bar and the New button floating above them.
class Shell extends ConsumerStatefulWidget {
  const Shell({super.key, required this.shell, required this.pages});

  final StatefulNavigationShell shell;
  final List<Widget> pages;

  @override
  ConsumerState<Shell> createState() => _ShellState();
}

class _ShellState extends ConsumerState<Shell> {
  /// A trial that ran on this phone and is over now is told once.
  Future<void> _trialNote(Plan? plan) async {
    final workspace = ref.read(workspaceProvider).value;
    if (plan == null || workspace == null || !plan.sold) return;
    final saved = await SharedPreferences.getInstance(), key = 'trial_seen_${workspace.id}';
    if (plan.onTrial) {
      await saved.setBool(key, true);
    } else if (saved.getBool(key) ?? false) {
      await saved.remove(key);
      if (mounted && (plan.free || plan.none)) await context.push('/plans/trial-ended');
    }
  }

  @override
  Widget build(BuildContext context) {
    // The first page asks for the workspace; a new account then starts with its first channel.
    ref.listen(freshProvider, (_, fresh) {
      if (!fresh) return;
      ref.read(freshProvider.notifier).set(false);
      context.push('/first-channel');
    });
    ref.listen(planProvider, (_, plan) => _trialNote(plan.value));
    if (ref.watch(workspaceProvider).value?.reviewOnly ?? false) {
      return const ApprovalsPage(home: true);
    }
    final now = widget.shell.currentIndex;
    final side = Directionality.of(context) == TextDirection.rtl ? -.06 : .06;
    return Scaffold(
      resizeToAvoidBottomInset: false,
      body: Stack(
        children: [
          for (final (i, page) in widget.pages.indexed)
            Positioned.fill(
              child: IgnorePointer(
                ignoring: i != now,
                child: ExcludeSemantics(
                  excluding: i != now,
                  // The old place is gone at once, the new one glides in from its own side.
                  child: AnimatedSlide(
                    offset: i == now || context.calm
                        ? Offset.zero
                        : Offset(i < now ? -side : side, 0),
                    duration: Duration(milliseconds: i == now ? 380 : 120),
                    curve: Motion.settle,
                    child: AnimatedOpacity(
                      opacity: i == now ? 1 : 0,
                      duration: Duration(milliseconds: i == now ? 260 : 90),
                      curve: i == now
                          ? const Interval(.25, 1, curve: Curves.easeOut)
                          : Curves.easeOut,
                      child: TickerMode(enabled: i == now, child: page),
                    ),
                  ),
                ),
              ),
            ),
          Positioned(
            left: 0,
            right: 0,
            bottom: 0,
            child: _Bar(
              now: now,
              writes: ref.watch(canWriteProvider),
              onTab: (i) {
                if (i != now) HapticFeedback.lightImpact();
                widget.shell.goBranch(i, initialLocation: i == now);
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _Bar extends StatelessWidget {
  const _Bar({required this.now, required this.writes, required this.onTab});

  final int now;
  final bool writes;
  final ValueChanged<int> onTab;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    final tabs = [
      ('calendar-days', t.tabPosts),
      ('lightbulb', t.tabIdeas),
      ('message-circle', t.tabCommunity),
      ('chart-no-axes-column', t.tabInsights),
    ];
    final bottom = MediaQuery.viewPaddingOf(context).bottom;
    return Padding(
      padding: EdgeInsets.fromLTRB(16, 8, 16, bottom > 0 ? bottom + 4 : 16),
      child: Row(
        children: [
          Expanded(
            child: Container(
              height: 66,
              padding: const EdgeInsets.all(4),
              decoration: BoxDecoration(
                color: c.raised,
                borderRadius: BorderRadius.circular(33),
                boxShadow: Shadows.float,
              ),
              child: Stack(
                children: [
                  AnimatedAlign(
                    duration: context.calm ? Duration.zero : const Duration(milliseconds: 360),
                    curve: Motion.glide,
                    alignment: AlignmentDirectional(-1 + 2 * now / (tabs.length - 1), 0),
                    child: FractionallySizedBox(
                      widthFactor: 1 / tabs.length,
                      child: DecoratedBox(
                        decoration: BoxDecoration(
                          color: c.soft,
                          borderRadius: BorderRadius.circular(29),
                        ),
                        child: const SizedBox.expand(),
                      ),
                    ),
                  ),
                  Row(
                    children: [
                      for (final (i, (icon, label)) in tabs.indexed)
                        Expanded(
                          child: Semantics(
                            selected: i == now,
                            button: true,
                            child: GestureDetector(
                              behavior: HitTestBehavior.opaque,
                              onTap: () => onTab(i),
                              child: SizedBox.expand(
                                child: Column(
                                  mainAxisAlignment: MainAxisAlignment.center,
                                  spacing: 3,
                                  children: [
                                    Pop(
                                      value: i == now,
                                      size: i == now ? 1.2 : 1,
                                      child: PmIcon(
                                        icon,
                                        size: 22,
                                        color: i == now ? c.brandText : c.ink3,
                                      ),
                                    ),
                                    Padding(
                                      padding: const EdgeInsets.symmetric(horizontal: 1),
                                      child: FittedBox(
                                        fit: BoxFit.scaleDown,
                                        child: Text(
                                          label,
                                          maxLines: 1,
                                          textScaler: TextScaler.noScaling,
                                          style: Ty.tiny.on(i == now ? c.brandText : c.ink3),
                                        ),
                                      ),
                                    ),
                                  ],
                                ),
                              ),
                            ),
                          ),
                        ),
                    ],
                  ),
                ],
              ),
            ),
          ),
          if (writes) ...[
            const SizedBox(width: 8),
            Press(
              label: t.newPost,
              onTap: () => showNew(context),
              child: Container(
                width: 66,
                height: 66,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: c.brand,
                  boxShadow: Shadows.float,
                ),
                child: const PmIcon('plus', size: 28, color: Palette.onBrand),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
