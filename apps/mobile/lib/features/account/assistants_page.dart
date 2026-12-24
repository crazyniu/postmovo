import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'account_data.dart';
import 'account_page.dart';

const _address = 'https://mcp.postmovo.com', _guide = 'https://postmovo.com/agents';

/// The assistants with access and what they did, or what one is good for while there is none.
class AssistantsPage extends ConsumerWidget {
  const AssistantsPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = context.t, state = ref.watch(assistantsProvider), all = state.value;
    if (all != null && all.isEmpty) return const AssistantIntro();
    final acts = _shown(ref.watch(assistantActsProvider).value ?? const []);
    return PmPage(
      bar: NavBar(
        title: t.assistants,
        end: RoundButton(
          'plus',
          label: t.connectOnComputer,
          onTap: () =>
              Navigator.of(context).push(risingRoute<void>(const AssistantIntro(close: true))),
        ),
      ),
      onRefresh: () {
        ref.invalidate(assistantActsProvider);
        return ref.refresh(assistantsProvider.future);
      },
      foot: all?.length == 1
          ? BigButton(
              t.disconnect(all!.first.name),
              kind: Kind.danger,
              onTap: () => _disconnect(context, ref, all.first),
            )
          : null,
      children: [
        if (all == null)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(assistantsProvider))
              : const Skeleton([72, 160])
        else ...[
          RowCard([
            for (final a in all)
              PmRow(
                icon: 'sparkles',
                title: a.name,
                sub: a.canWrite ? t.mayWrite : t.mayRead,
                end: Pill(t.connected, color: context.c.ok, ground: context.c.okSoft),
                onTap: all.length == 1 ? null : () => _disconnect(context, ref, a),
              ),
          ]),
          if (acts.isNotEmpty) ...[
            Text(t.lately, style: Ty.subS.on(context.c.ink2)),
            RowCard([
              for (final act in acts)
                PmRow(
                  icon: act.icon,
                  title: act.words(context),
                  sub: act.failed ? t.didFail : act.by,
                  subColor: act.failed ? context.c.bad : null,
                  value: act.at.sameDay(DateTime.now())
                      ? context.clock(act.at)
                      : context.shortDate(act.at),
                ),
            ]),
          ],
          Hint('eye', t.assistantMarks),
        ],
      ],
    );
  }

  Future<void> _disconnect(BuildContext context, WidgetRef ref, Assistant a) async {
    final t = context.t;
    if (!await confirm(
      context,
      title: t.disconnectTitle(a.name),
      text: t.disconnectText,
      yes: t.disconnect(a.name),
    )) {
      return;
    }
    try {
      await ref.read(apiProvider).delete('/api-tokens/${a.id}');
      ref.invalidate(assistantsProvider);
    } on ApiError catch (e) {
      if (context.mounted) say(context, troubleText(context, e), bad: true);
    }
  }
}

class _Act {
  _Act(Json raw)
    : tool = raw['tool_name'] as String? ?? '',
      by = raw['client_name'] as String? ?? '',
      failed = raw['status'] == 'error' || raw['status'] == 'failed',
      at = DateTime.parse(raw['created_at'] as String).toLocal();

  final String tool, by;
  final bool failed;
  final DateTime at;

  bool get reads =>
      tool.startsWith('list_') || tool.startsWith('get_') || tool.startsWith('search_');

  String get icon => switch (tool) {
    'create_post' || 'update_post' || 'set_post_variants' || 'create_scratchpad_draft' => 'pencil',
    'schedule_post' || 'add_post_to_queue' || 'cancel_post' => 'calendar-clock',
    'publish_post_now' => 'send',
    'delete_post' => 'trash-2',
    'reply_to_comment' || 'reply_to_variant' || 'act_on_inbox_item' => 'message-circle',
    'create_scratchpad_item' || 'update_scratchpad_item' => 'lightbulb',
    'upload_media_from_url' => 'image',
    _ => reads ? 'eye' : 'sparkles',
  };

  String words(BuildContext context) {
    final t = context.t;
    return switch (tool) {
      'create_post' || 'create_scratchpad_draft' => t.didWrite,
      'update_post' || 'set_post_variants' => t.didChange,
      'schedule_post' || 'add_post_to_queue' => t.didPlan,
      'publish_post_now' => t.didPublish,
      'cancel_post' => t.didCancel,
      'delete_post' => t.didDelete,
      'reply_to_comment' || 'reply_to_variant' || 'act_on_inbox_item' => t.didReply,
      'create_scratchpad_item' || 'update_scratchpad_item' => t.didIdea,
      'upload_media_from_url' => t.didMedia,
      _ => reads ? t.didRead : t.didOther,
    };
  }
}

/// An assistant looks up a lot before it does one thing: several looks in a row count once.
List<_Act> _shown(List<Json> rows) {
  final acts = <_Act>[];
  for (final act in rows.map(_Act.new)) {
    if (!(act.reads && acts.isNotEmpty && acts.last.reads)) acts.add(act);
  }
  return acts.take(12).toList();
}

class AssistantIntro extends ConsumerWidget {
  const AssistantIntro({super.key, this.close = false});

  final bool close;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t;
    return PmPage(
      bar: NavBar(title: t.assistants, close: close),
      gap: 8,
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          Text(t.connectOnComputer, textAlign: TextAlign.center, style: Ty.subM.on(c.ink2)),
          BigButton(
            t.emailSteps,
            onTap: () => _write(context, ref.read(meProvider).value?.email ?? ''),
          ),
          BigButton(
            t.copyAddress,
            kind: Kind.plain,
            onTap: () {
              Clipboard.setData(const ClipboardData(text: _address));
              say(context, t.copied);
            },
          ),
        ],
      ),
      children: [
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: Rise.pop(
            child: Bob(
              by: 3,
              child: IconTile('sparkles', size: 60, color: Palette.onBrand, ground: c.brand),
            ),
          ),
        ),
        const SizedBox(height: 2),
        Text(t.assistantsTitle, style: Ty.large.on(c.ink)),
        Text(t.assistantsText, style: Ty.body.on(c.ink2)),
        const SizedBox(height: 6),
        for (final ask in [t.askOne, t.askTwo, t.askThree])
          PmCard(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
            child: Row(
              spacing: 12,
              children: [
                PmIcon('message-circle', size: 19, color: c.brandText),
                Expanded(child: Text(ask, style: Ty.body.on(c.ink))),
              ],
            ),
          ),
        const SizedBox(height: 4),
        Hint('shield-check', t.assistantsSafe),
      ],
    );
  }

  /// Their own mail app, to themselves: the steps wait on the computer.
  Future<void> _write(BuildContext context, String to) async {
    final t = context.t;
    String part(String s) => Uri.encodeComponent(s);
    final mail = Uri.parse(
      'mailto:${part(to)}?subject=${part(t.stepsSubject)}&body=${part(t.stepsBody(_guide, _address))}',
    );
    var open = false;
    try {
      open = await launchUrl(mail);
    } on PlatformException {
      // No mail app on this phone.
    }
    if (open || !context.mounted) return;
    Clipboard.setData(const ClipboardData(text: _guide));
    say(context, t.copied);
  }
}
