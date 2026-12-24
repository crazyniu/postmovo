import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../core/session.dart';
import 'controls.dart';
import 'marks.dart';
import 'motion.dart';
import 'tokens.dart';

/// The head of a tab: its name, a line below, and the way to the account.
class TabHeader extends ConsumerWidget {
  const TabHeader({
    super.key,
    required this.title,
    this.sub,
    this.onTitle,
    this.under,
    this.action,
  });

  final String title;
  final String? sub;
  final VoidCallback? onTitle;

  /// Instead of [sub], when the line can be pressed.
  final Widget? under, action;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c;
    final name = Words(
      title,
      child: FittedBox(
        fit: BoxFit.scaleDown,
        child: Text(title, style: Ty.large.on(c.ink)),
      ),
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 6, 20, 6),
      child: Row(
        spacing: 16,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(
                  header: true,
                  child: onTitle == null ? name : Press(onTap: onTitle, child: name),
                ),
                under ??
                    Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: Text(
                        sub ?? '',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Ty.sub.on(c.ink3),
                      ),
                    ),
              ],
            ),
          ),
          ?action,
          const AccountButton(),
        ],
      ),
    );
  }
}

/// The workspace's picture, which leads to the account.
class AccountButton extends ConsumerWidget {
  const AccountButton({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final workspace = ref.watch(workspaceProvider).value;
    return Press(
      label: context.t.account,
      onTap: () => context.push('/account'),
      child: Avatar(url: workspace?.avatar ?? '', name: workspace?.name ?? '', size: 44),
    );
  }
}
