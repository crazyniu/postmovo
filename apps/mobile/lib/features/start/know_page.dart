import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/notes.dart';
import '../../core/push.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';
import '../posts/posts_data.dart';

/// Whether the page about notifications belongs after the first channel: once, and only where
/// pushes can come.
Future<bool> wantsKnowPage(WidgetRef ref) async {
  try {
    final push = await ref.read(pushProvider.future);
    return push.offered && push.allowed == Allowed.unasked;
  } on Exception {
    return false;
  }
}

/// Says what the notifications are for before the system asks.
class KnowPage extends ConsumerStatefulWidget {
  const KnowPage({super.key});

  @override
  ConsumerState<KnowPage> createState() => _KnowPageState();
}

class _KnowPageState extends ConsumerState<KnowPage> {
  bool _busy = false;

  Future<void> _end(Future<void> Function(PushNotifier push) act) async {
    if (_busy) return;
    setState(() => _busy = true);
    await act(ref.read(pushProvider.notifier));
    if (mounted) context.pop();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    final channels = ref.watch(channelsProvider).value ?? const <Channel>[];
    final channel = channels.lastOrNull;
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (done, _) => done ? null : _end((push) => push.leave()),
      child: Scaffold(
        body: SafeArea(
          minimum: const EdgeInsets.only(bottom: 16),
          child: LayoutBuilder(
            builder: (context, box) => SingleChildScrollView(
              padding: const EdgeInsets.symmetric(horizontal: 20),
              child: ConstrainedBox(
                constraints: BoxConstraints(minHeight: box.maxHeight),
                child: IntrinsicHeight(
                  child: Column(
                    children: [
                      const SizedBox(height: 56),
                      if (channel != null) ...[
                        Avatar(
                          url: channel.avatar,
                          name: channel.name,
                          platform: channel.platform,
                          size: 96,
                          ring: c.bg,
                        ),
                        const SizedBox(height: 14),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          spacing: 6,
                          children: [
                            PmIcon('circle-check', size: 18, color: c.ok),
                            Flexible(
                              child: Text(
                                channel.name,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: Ty.subS.on(c.ink),
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 28),
                      ],
                      _Sample(platform: channel?.platform ?? 'instagram'),
                      const Spacer(),
                      const SizedBox(height: 32),
                      Semantics(
                        header: true,
                        child: Text(
                          t.knowTitle,
                          textAlign: TextAlign.center,
                          style: Ty.large.on(c.ink),
                        ),
                      ),
                      const SizedBox(height: 8),
                      Text(t.knowText, textAlign: TextAlign.center, style: Ty.body.on(c.ink2)),
                      const Spacer(),
                      const SizedBox(height: 32),
                      BigButton(t.knowTurnOn, busy: _busy, onTap: () => _end((push) => push.ask())),
                      const SizedBox(height: 6),
                      BigButton(
                        t.notNow,
                        kind: Kind.ghost,
                        onTap: _busy ? null : () => _end((push) => push.leave()),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Sample extends StatelessWidget {
  const _Sample({required this.platform});

  final String platform;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return ExcludeSemantics(
      child: Stack(
        alignment: Alignment.topCenter,
        children: [
          Positioned(
            bottom: 0,
            left: 36,
            right: 36,
            child: Container(
              height: 40,
              decoration: BoxDecoration(
                color: c.raised.withValues(alpha: .7),
                borderRadius: BorderRadius.circular(20),
              ),
            ),
          ),
          Container(
            margin: const EdgeInsets.fromLTRB(16, 0, 16, 18),
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: c.raised,
              borderRadius: BorderRadius.circular(22),
              boxShadow: Shadows.float,
            ),
            child: Row(
              spacing: 12,
              children: [
                Container(
                  width: 40,
                  height: 40,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: Palette.light.brand,
                    borderRadius: BorderRadius.circular(11),
                  ),
                  child: const Plane(size: 34),
                ),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Expanded(child: Text(t.noteLive, style: Ty.subS.on(c.ink))),
                          Text(t.now, style: Ty.cap.on(c.ink3)),
                        ],
                      ),
                      Text(
                        t.knowSample(networkName(platform)),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Ty.sub.on(c.ink2),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
