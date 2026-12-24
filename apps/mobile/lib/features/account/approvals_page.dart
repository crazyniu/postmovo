import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tab_header.dart';
import '../../ui/tokens.dart';
import '../posts/posts_data.dart';
import 'account_data.dart';

/// One post after the other: to the right it is approved, to the left it goes back.
class ApprovalsPage extends ConsumerStatefulWidget {
  const ApprovalsPage({super.key, this.home = false});

  /// For people who do nothing else here this is the whole app.
  final bool home;

  @override
  ConsumerState<ApprovalsPage> createState() => _ApprovalsPageState();
}

class _ApprovalsPageState extends ConsumerState<ApprovalsPage> with SingleTickerProviderStateMixin {
  static const _throw = 110.0;

  late final _fly = AnimationController(vsync: this, duration: const Duration(milliseconds: 450));
  final _decided = <String>{};
  double _dx = 0, _from = 0, _to = 0;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _fly.addListener(
      () => setState(() => _dx = _from + (_to - _from) * Motion.glide.transform(_fly.value)),
    );
  }

  @override
  void dispose() {
    _fly.dispose();
    super.dispose();
  }

  /// A light tick in the hand when letting go would decide, and when it no longer would.
  void _drag(double by) {
    final before = _dx.abs() >= _throw;
    setState(() => _dx += by);
    if (before != _dx.abs() >= _throw) HapticFeedback.selectionClick();
  }

  Future<void> _go(double to) async {
    _from = _dx;
    _to = to;
    if (context.calm) {
      setState(() => _dx = to);
    } else {
      await _fly.forward(from: 0);
    }
  }

  Future<void> _decide(Review review, String workspaceId, {required bool approve}) async {
    final t = context.t;
    var feedback = '';
    if (!approve) {
      final said = await showSheet<String>(context, (_) => _SendBack(review));
      if (!mounted) return;
      if (said == null) {
        await _go(0);
        return;
      }
      feedback = said;
    }
    HapticFeedback.lightImpact();
    final width = MediaQuery.sizeOf(context).width;
    setState(() => _busy = true);
    Object? trouble;
    final sent = ref
        .read(apiProvider)
        .put('/publications/${review.postId}/reviews/${review.id}', {
          'decision': approve ? 'approved' : 'changes_requested',
          'expected_epoch': review.epoch,
          'feedback': feedback,
        })
        .then<void>((_) {}, onError: (Object e) => trouble = e);
    await _go(approve ? width * 1.2 : -width * 1.2);
    await sent;
    if (!mounted) return;
    setState(() {
      _busy = false;
      if (trouble == null) {
        _decided.add(review.id);
        _dx = 0;
      }
    });
    switch (trouble) {
      case null:
        say(context, approve ? t.approved : t.sentBack);
        postsChanged(ref);
      case final e:
        await _go(0);
        if (!mounted) return;
        final moved = e is ApiError && e.trouble == Trouble.conflict;
        say(context, moved ? t.reviewChanged : troubleText(context, e), bad: true);
    }
    ref.invalidate(reviewsProvider(workspaceId));
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, workspace = ref.watch(workspaceProvider).value;
    final state = workspace == null ? null : ref.watch(reviewsProvider(workspace.id));
    final all = state?.value?.where((r) => !_decided.contains(r.id)).toList();
    final now = all?.firstOrNull, next = all == null || all.length < 2 ? null : all[1];
    if (now == null) {
      return PmPage(
        bar: _bar(t.approvals),
        onRefresh: workspace == null
            ? null
            : () => ref.refresh(reviewsProvider(workspace.id).future),
        children: [
          if (all != null)
            EmptyBox(icon: 'circle-check', title: t.nothingToApprove, text: t.nothingToApproveText)
          else if (state?.hasError ?? false)
            TroubleBox(state!.error!, onRetry: () => ref.invalidate(reviewsProvider))
          else
            const Skeleton([420]),
        ],
      );
    }
    return Scaffold(
      appBar: _bar(t.waitingForYou(all!.length)),
      bottomNavigationBar: Foot(
        child: Row(
          spacing: 10,
          children: [
            Expanded(
              child: BigButton(
                t.sendBack,
                kind: Kind.plain,
                onTap: _busy ? null : () => _decide(now, workspace!.id, approve: false),
              ),
            ),
            Expanded(
              child: BigButton(
                t.approve,
                onTap: _busy ? null : () => _decide(now, workspace!.id, approve: true),
              ),
            ),
          ],
        ),
      ),
      body: Rise(
        dy: 40,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(20, 14, 20, 12),
          child: Stack(
            alignment: Alignment.topCenter,
            children: [
              // The next one looks out below, and comes up while the first leaves.
              if (next != null)
                Transform.translate(
                  offset: Offset(0, 16 * (1 - _away)),
                  child: Transform.scale(
                    scale: .94 + .06 * _away,
                    alignment: Alignment.bottomCenter,
                    child: _Card(next, key: ValueKey(next.id), dim: 1 - _away),
                  ),
                ),
              GestureDetector(
                onHorizontalDragUpdate: _busy ? null : (d) => _drag(d.delta.dx),
                onHorizontalDragEnd: _busy
                    ? null
                    : (d) {
                        final reach = _dx + (d.primaryVelocity ?? 0) * .12;
                        if (reach.abs() < _throw) {
                          _go(0);
                        } else {
                          _decide(now, workspace!.id, approve: reach > 0);
                        }
                      },
                child: Transform.translate(
                  offset: Offset(_dx, 0),
                  child: Transform.rotate(
                    angle: _dx / 2600,
                    child: _Card(now, key: ValueKey(now.id), lean: _dx / _throw),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  NavBar _bar(String title) =>
      NavBar(title: title, home: widget.home, end: widget.home ? const AccountButton() : null);

  double get _away => (_dx.abs() / 300).clamp(0, 1);
}

class _Card extends StatelessWidget {
  const _Card(this.review, {super.key, this.lean = 0, this.dim = 0});

  final Review review;

  /// -1 is far enough to send back, 1 to approve.
  final double lean, dim;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, post = review.post, cover = post.cover;
    return Stack(
      children: [
        Container(
          width: double.infinity,
          decoration: BoxDecoration(
            color: c.card,
            borderRadius: BorderRadius.circular(Radii.l),
            boxShadow: c.dark ? null : Shadows.card,
          ),
          clipBehavior: Clip.antiAlias,
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 14,
              children: [
                Row(
                  spacing: 10,
                  children: [
                    Avatar(url: '', name: review.from),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            review.from,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: Ty.subS.on(c.ink),
                          ),
                          Text(
                            post.plannedAt == null
                                ? t.notTimed
                                : t.forDay(context.dayAndTime(post.plannedAt!)),
                            style: Ty.sub.on(c.ink3),
                          ),
                        ],
                      ),
                    ),
                    NetworkRow(post.platforms.take(4).toList(), size: 24),
                  ],
                ),
                if (cover != null)
                  AspectRatio(
                    aspectRatio: cover.width > 0 && cover.height > 0
                        ? (cover.width / cover.height).clamp(.85, 1.8)
                        : 1.1,
                    child: Picture(cover.thumb, radius: Radii.m, width: double.infinity),
                  ),
                Text(post.text, style: Ty.body.on(c.ink)),
                if (review.note.isNotEmpty)
                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: c.bg,
                      borderRadius: BorderRadius.circular(Radii.m),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      spacing: 8,
                      children: [
                        PmIcon('message-circle', size: 17, color: c.ink3),
                        Expanded(child: Text(review.note, style: Ty.sub.on(c.ink2))),
                      ],
                    ),
                  ),
              ],
            ),
          ),
        ),
        if (dim > 0)
          Positioned.fill(
            child: IgnorePointer(
              child: DecoratedBox(
                decoration: BoxDecoration(
                  color: c.bg.withValues(alpha: .55 * dim),
                  borderRadius: BorderRadius.circular(Radii.l),
                ),
              ),
            ),
          ),
        if (lean != 0)
          Positioned(
            top: 78,
            left: lean > 0 ? 30 : null,
            right: lean < 0 ? 30 : null,
            child: Opacity(
              opacity: lean.abs().clamp(0, 1),
              child: AnimatedScale(
                scale: lean.abs() >= 1 ? 1.18 : .9,
                duration: context.calm ? Duration.zero : const Duration(milliseconds: 220),
                curve: Motion.spring,
                child: Pill(
                  lean > 0 ? t.approve : t.sendBack,
                  icon: lean > 0 ? 'check' : 'undo-2',
                  color: lean > 0 ? c.ok : c.bad,
                  ground: lean > 0 ? c.okSoft : c.badSoft,
                ),
              ),
            ),
          ),
      ],
    );
  }
}

class _SendBack extends StatefulWidget {
  const _SendBack(this.review);

  final Review review;

  @override
  State<_SendBack> createState() => _SendBackState();
}

class _SendBackState extends State<_SendBack> {
  final _text = TextEditingController();

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(t.whatToChange, sub: t.whatToChangeHint(widget.review.from)),
        Container(
          padding: const EdgeInsets.all(14),
          decoration: BoxDecoration(color: c.fill, borderRadius: BorderRadius.circular(Radii.m)),
          child: TextField(
            controller: _text,
            autofocus: true,
            minLines: 3,
            maxLines: 7,
            maxLength: 1000,
            buildCounter: (_, {required currentLength, required isFocused, maxLength}) => null,
            onChanged: (_) => setState(() {}),
            style: Ty.body.on(c.ink),
            decoration: InputDecoration.collapsed(
              hintText: t.whatToChange,
              hintStyle: Ty.body.on(c.ink3),
            ),
          ),
        ),
        const SizedBox(height: 14),
        BigButton(
          t.sendBack,
          onTap: _text.text.trim().isEmpty
              ? null
              : () => Navigator.of(context).pop(_text.text.trim()),
        ),
      ],
    );
  }
}
