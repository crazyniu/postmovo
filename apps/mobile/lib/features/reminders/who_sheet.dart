import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../core/notes.dart';
import '../../core/push.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';

/// Who posts it to this channel. Gives true for the person, false for PostMovo, null when closed.
Future<bool?> askWhoPosts(
  BuildContext context, {
  required Channel channel,
  required bool byPerson,
  required DateTime? at,
  required List<String> others,
}) => showSheet<bool>(context, (_) => _WhoSheet(channel, byPerson, at, others));

class _WhoSheet extends ConsumerStatefulWidget {
  const _WhoSheet(this.channel, this.byPerson, this.at, this.others);

  final Channel channel;
  final bool byPerson;
  final DateTime? at;

  /// The platforms that go out by themselves.
  final List<String> others;

  @override
  ConsumerState<_WhoSheet> createState() => _WhoSheetState();
}

class _WhoSheetState extends ConsumerState<_WhoSheet> {
  late bool _mine = widget.byPerson;

  /// What only the network's own app can add.
  static List<(String, String)> _extras(BuildContext context, String platform) {
    final t = context.t;
    return switch (platform) {
      'instagram' || 'facebook' => [
        ('play', t.withMusic),
        ('smile', t.withStickers),
        ('chart-no-axes-column', t.withPolls),
      ],
      'tiktok' => [('play', t.withMusic), ('sparkles', t.withEffects), ('smile', t.withStickers)],
      _ => const [],
    };
  }

  Future<void> _done() async {
    // Reminders without the right to show them would be a promise nobody keeps.
    if (_mine && !await Notes.allowed()) {
      final push = ref.read(pushProvider).value;
      final yes = push?.allowed != Allowed.no && await ref.read(pushProvider.notifier).ask();
      if (!mounted) return;
      if (!yes) {
        final t = context.t;
        Navigator.of(context).pop(true);
        say(
          context,
          t.allowReminders,
          action: t.openSettings,
          onAction: Notes.plugin.openAppNotificationSettings,
        );
        return;
      }
    }
    if (mounted) Navigator.of(context).pop(_mine);
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, at = widget.at, others = widget.others.map(networkName).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(t.whoPostsTo(networkName(widget.channel.platform))),
        _Choice(
          icon: 'send',
          title: t.autoPosts,
          sub: at == null ? t.autoPostsSub : t.autoPostsAt(_lower(context.dayAndTime(at))),
          on: !_mine,
          onTap: () => setState(() => _mine = false),
        ),
        const SizedBox(height: 12),
        _Choice(
          icon: 'bell',
          title: t.iPost,
          sub: t.iPostSub,
          extras: _extras(context, widget.channel.platform),
          on: _mine,
          onTap: () => setState(() => _mine = true),
        ),
        if (_mine && others.isNotEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 14, 4, 0),
            child: Text(
              t.othersAuto(others.length, others.join(', ')),
              style: Ty.sub.on(context.c.ink3),
            ),
          ),
        const SizedBox(height: 18),
        BigButton(
          !_mine
              ? t.done
              : at == null
              ? t.remindMe
              : t.remindMeAt(context.clock(at)),
          onTap: _done,
        ),
      ],
    );
  }

  static String _lower(String words) =>
      words.isEmpty ? words : words[0].toLowerCase() + words.substring(1);
}

class _Choice extends StatelessWidget {
  const _Choice({
    required this.icon,
    required this.title,
    required this.sub,
    required this.on,
    required this.onTap,
    this.extras = const [],
  });

  final String icon, title, sub;
  final bool on;
  final VoidCallback onTap;
  final List<(String, String)> extras;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Semantics(
      selected: on,
      child: Press(
        onTap: () {
          HapticFeedback.selectionClick();
          onTap();
        },
        child: AnimatedContainer(
          duration: Motion.tab,
          padding: const EdgeInsets.all(15),
          decoration: BoxDecoration(
            color: on ? c.soft : c.raised,
            borderRadius: BorderRadius.circular(Radii.l),
          ),
          foregroundDecoration: BoxDecoration(
            borderRadius: BorderRadius.circular(Radii.l),
            border: Border.all(color: on ? c.brand : c.line, width: on ? 2 : 1),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 12,
            children: [
              Row(
                spacing: 12,
                children: [
                  IconTile(
                    icon,
                    color: on ? Palette.onBrand : c.brandText,
                    ground: on ? c.brand : c.soft,
                    size: 40,
                  ),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(title, style: Ty.bodyM.on(c.ink)),
                        Text(sub, style: Ty.sub.on(c.ink2)),
                      ],
                    ),
                  ),
                  Tick(on),
                ],
              ),
              if (extras.isNotEmpty)
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    for (final (icon, name) in extras)
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
                        decoration: BoxDecoration(
                          color: on ? c.raised : c.soft,
                          borderRadius: BorderRadius.circular(13),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          spacing: 4,
                          children: [
                            PmIcon(icon, size: 13, color: c.brandText),
                            Text(name, style: Ty.capS.on(c.brandText)),
                          ],
                        ),
                      ),
                  ],
                ),
            ],
          ),
        ),
      ),
    );
  }
}
