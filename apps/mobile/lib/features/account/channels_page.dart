import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../posts/posts_data.dart';
import 'account_data.dart';
import 'account_page.dart';

class ChannelsPage extends ConsumerWidget {
  const ChannelsPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, state = ref.watch(channelsProvider), channels = state.value;
    final queued = ref.watch(queuedProvider).value ?? const {},
        paused = ref.watch(pausedProvider).value ?? const {};
    final plan = ref.watch(planProvider).value, locked = plan?.locked ?? const {};
    final mayConnect = ref.watch(workspaceProvider).value?.canConnect ?? false;
    void add() => context.push('/channels/add');
    return PmPage(
      bar: NavBar(
        title: t.channels,
        end: mayConnect ? RoundButton('plus', label: t.addChannel, onTap: add) : null,
      ),
      onRefresh: () {
        ref
          ..invalidate(queuedProvider)
          ..invalidate(planProvider);
        return ref.refresh(channelsProvider.future);
      },
      children: [
        if (channels == null)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(channelsProvider))
              : const Skeleton([230])
        else if (channels.isEmpty)
          EmptyBox(
            icon: 'plug',
            title: t.noChannels,
            text: t.noChannelsText,
            action: mayConnect ? t.addChannel : null,
            onAction: add,
          )
        else ...[
          RowCard(inset: 0, [
            for (final ch in channels)
              PmRow(
                lead: Avatar(url: ch.avatar, name: ch.name, platform: ch.platform, size: 44),
                title: ch.name,
                sub: ch.signedOut
                    ? t.signedOutShort(networkName(ch.platform))
                    : locked.contains(ch.id)
                    ? t.notInPlan
                    : paused.contains(ch.id)
                    ? t.queuePaused
                    : t.plannedCount(queued[ch.id] ?? 0),
                subColor: ch.signedOut
                    ? c.bad
                    : paused.contains(ch.id) || locked.contains(ch.id)
                    ? c.warn
                    : null,
                end: ch.signedOut && mayConnect
                    ? SmallButton(
                        t.signIn,
                        kind: Kind.primary,
                        onTap: () => context.push('/channels/${ch.id}/sign-in'),
                      )
                    : null,
                onTap: () => _open(context, ref, ch, mayConnect),
              ),
          ]),
          if (mayConnect)
            Press(
              onTap: add,
              child: CustomPaint(
                painter: DashedFrame(color: c.ink3.withValues(alpha: .6), radius: Radii.l),
                child: Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
                  child: PmRow(
                    lead: Container(
                      width: 40,
                      height: 40,
                      alignment: Alignment.center,
                      decoration: BoxDecoration(shape: BoxShape.circle, color: c.soft),
                      child: PmIcon('plus', size: 20, color: c.brandText),
                    ),
                    title: t.addChannel,
                    sub: plan == null || !plan.sold || plan.channels == null
                        ? null
                        : plan.locked.isNotEmpty
                        ? t.channelsOnLocked(plan.on, plan.locked.length)
                        : plan.free
                        ? t.usedOnFree(plan.used, plan.channels!)
                        : t.channelsUsed(plan.used, plan.channels!),
                  ),
                ),
              ),
            ),
          Hint('shield-check', t.channelsHint),
        ],
      ],
    );
  }

  void _open(BuildContext context, WidgetRef ref, Channel channel, bool mayConnect) {
    final t = context.t;
    showSheet<void>(
      context,
      (sheet) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            spacing: 14,
            children: [
              Avatar(
                url: channel.avatar,
                name: channel.name,
                platform: channel.platform,
                size: 52,
                ring: context.c.raised,
              ),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      channel.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Ty.title.on(context.c.ink),
                    ),
                    Text(networkName(channel.platform), style: Ty.sub.on(context.c.ink3)),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 14),
          PmRow(
            icon: 'clock',
            title: t.postingTimes,
            onTap: () {
              Navigator.of(sheet).pop();
              context.push('/posting-times', extra: channel.id);
            },
          ),
          if (mayConnect) ...[
            PmRow(
              icon: 'refresh-cw',
              title: t.signInAgainTitle(networkName(channel.platform)),
              onTap: () {
                Navigator.of(sheet).pop();
                context.push('/channels/${channel.id}/sign-in');
              },
            ),
            PmRow(
              icon: 'trash-2',
              iconColor: context.c.bad,
              iconGround: context.c.badSoft,
              title: t.removeChannel,
              titleColor: context.c.bad,
              chevron: false,
              onTap: () {
                Navigator.of(sheet).pop();
                _remove(context, ref, channel);
              },
            ),
          ],
        ],
      ),
    );
  }

  Future<void> _remove(BuildContext context, WidgetRef ref, Channel channel) async {
    final t = context.t;
    final sure = await confirm(
      context,
      title: t.removeChannelTitle(channel.name),
      text: t.removeChannelText(networkName(channel.platform)),
      yes: t.removeChannel,
    );
    if (!sure) return;
    try {
      await ref.read(apiProvider).delete('/accounts/${channel.id}');
      channelsChanged(ref);
      postsChanged(ref);
      if (context.mounted) say(context, t.removed);
    } on ApiError catch (e) {
      if (context.mounted) say(context, troubleText(context, e), bad: true);
    }
  }
}

/// After a channel came, went or signed in again.
void channelsChanged(WidgetRef ref) => ref
  ..invalidate(channelsProvider)
  ..invalidate(planProvider)
  ..invalidate(queuedProvider)
  ..invalidate(networksProvider);
