import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import '../posts/posts_data.dart';
import 'compose_page.dart';
import 'composer.dart';
import 'kept.dart';

/// Everything unfinished, the same as on the computer, newest first.
class DraftsPage extends ConsumerStatefulWidget {
  const DraftsPage({super.key});

  @override
  ConsumerState<DraftsPage> createState() => _DraftsPageState();
}

class _DraftsPageState extends ConsumerState<DraftsPage> {
  final _search = TextEditingController();
  final _gone = <String>{};
  bool _searching = false;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<bool> _delete(Post post) async {
    final t = context.t;
    if (!await confirm(context, title: t.deleteDraftTitle, text: t.deletePostText, yes: t.delete)) {
      return false;
    }
    try {
      await ref.read(apiProvider).delete('/publications/${post.id}', {
        'confirm': true,
        'expected_revision': post.revision,
      });
      return true;
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
      return false;
    }
  }

  /// What only this phone has. A planned post itself stays as it was.
  Future<bool> _drop(Kept kept) async {
    final t = context.t, box = ref.read(outboxProvider.notifier);
    if (!await confirm(context, title: t.deleteDraftTitle, text: t.deleteKeptText, yes: t.delete)) {
      return false;
    }
    if (await box.lend(kept.key) == null) return false;
    await box.drop(kept.key);
    await box.close(kept.key);
    return true;
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, drafts = ref.watch(draftsProvider), all = drafts.value;
    final word = _search.text.trim().toLowerCase();
    final kept = [
      for (final k in ref.watch(keptHereProvider))
        if (!k.isIdea && (word.isEmpty || k.text.toLowerCase().contains(word))) k,
    ];
    final here = {for (final k in kept) ?k.id}, torn = kept.where((k) => k.theirs != null);
    final shown = [
      for (final p in all ?? const <Post>[])
        if (!_gone.contains(p.id) &&
            !here.contains(p.id) &&
            (word.isEmpty || p.text.toLowerCase().contains(word)))
          p,
    ];
    return PmPage(
      gap: 12,
      show: all == null,
      padding: const EdgeInsets.fromLTRB(20, 0, 20, 24),
      onRefresh: () {
        unawaited(ref.read(outboxProvider.notifier).send());
        return ref.refresh(draftsProvider.future);
      },
      bar: NavBar(
        close: true,
        title: t.drafts,
        end: (all?.length ?? 0) < 5
            ? null
            : RoundButton(
                _searching ? 'x' : 'search',
                label: t.search,
                onTap: () => setState(() {
                  _searching = !_searching;
                  _search.clear();
                }),
              ),
      ),
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 12,
        children: [
          if (shown.isNotEmpty) Text(t.draftsEverywhere, style: Ty.cap.on(context.c.ink3)),
          BigButton(t.writePost, onTap: () => context.push('/compose')),
        ],
      ),
      children: [
        Reveal(
          child: !_searching
              ? null
              : Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: SearchField(
                    controller: _search,
                    hint: t.search,
                    autofocus: true,
                    onChanged: (_) => setState(() {}),
                  ),
                ),
        ),
        if (torn.isNotEmpty)
          PmCard(
            color: context.c.warnSoft,
            padding: const EdgeInsets.all(14),
            onTap: () => context.push('/compose/${torn.first.key}'),
            child: Row(
              spacing: 10,
              children: [
                PmIcon('triangle-alert', size: 20, color: context.c.warn),
                Expanded(child: Text(t.draftsTorn(torn.length), style: Ty.subM.on(context.c.warn))),
                Text(t.pickOne, style: Ty.subS.on(context.c.warn)),
                PmIcon('chevron-right', size: 16, color: context.c.warn, flip: true),
              ],
            ),
          ),
        for (final k in kept)
          _Swipe(
            key: ValueKey(k.key),
            onDelete: () => _drop(k),
            child: _KeptDraft(k, onTap: () => context.push('/compose/${k.key}')),
          ),
        if (all == null && kept.isNotEmpty)
          const SizedBox()
        else if (all == null)
          drafts.hasError
              ? TroubleBox(drafts.error!, onRetry: () => ref.invalidate(draftsProvider))
              : const Skeleton([110, 110, 110])
        else if (shown.isEmpty && kept.isEmpty)
          EmptyBox(
            icon: 'pencil',
            title: word.isEmpty ? t.noDrafts : t.nothingFound,
            text: word.isEmpty ? t.noDraftsText : '',
          )
        else
          for (final post in shown)
            _Swipe(
              key: ValueKey(post.id),
              onDelete: () => _delete(post),
              onGone: () {
                setState(() => _gone.add(post.id));
                ref.invalidate(draftsProvider);
              },
              child: _Draft(post, onTap: () => context.push('/compose/${post.id}')),
            ),
      ],
    );
  }
}

class _Swipe extends StatelessWidget {
  const _Swipe({super.key, required this.onDelete, required this.child, this.onGone});

  final Future<bool> Function() onDelete;
  final VoidCallback? onGone;
  final Widget child;

  @override
  Widget build(BuildContext context) => Dismissible(
    key: key!,
    direction: DismissDirection.endToStart,
    confirmDismiss: (_) => onDelete(),
    onDismissed: (_) => onGone?.call(),
    background: Container(
      alignment: AlignmentDirectional.centerEnd,
      padding: const EdgeInsets.symmetric(horizontal: 24),
      decoration: BoxDecoration(
        color: context.c.badSoft,
        borderRadius: BorderRadius.circular(Radii.l),
      ),
      child: PmIcon('trash-2', size: 22, color: context.c.bad),
    ),
    child: child,
  );
}

/// A draft the server does not have yet, or not like this.
class _KeptDraft extends ConsumerWidget {
  const _KeptDraft(this.kept, {required this.onTap});

  final Kept kept;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, wish = kept.wish, refused = kept.refused;
    final all = ref.watch(channelsProvider).value ?? const <Channel>[];
    final picture = [for (final p in kept.raw['parts'] as List) ...(p as Json)['media'] as List]
        .map((m) => Attachment.kept(m as Json, kept.folder))
        .firstOrNull;
    final (words, bad) = kept.theirs != null
        ? (t.twoVersions, true)
        : kept.late != null
        ? (t.planPassed(context.dayAndTime(kept.late!)), true)
        : refused == Composer.goneMark
        ? (t.deletedElsewhere, true)
        : refused == Composer.outMark
        ? (t.wentOutElsewhere, true)
        : refused == Composer.linkMark
        ? (t.xLinkCosts, true)
        : refused != null
        ? (refused.isEmpty ? t.notReady : refused, true)
        : wish != null
        ? (wish.at == null ? t.goesOutSoon : t.plansSoon(context.dayAndTime(wish.at!)), false)
        : kept.unsent
        ? (t.notSavedYet, true)
        : (t.onThisPhone, false);
    return PmCard(
      onTap: onTap,
      padding: const EdgeInsets.all(14),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 12,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 8,
              children: [
                Text(
                  kept.text.isEmpty ? t.noTextYet : kept.text.replaceAll(RegExp(r'\s*\n\s*'), ' '),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: Ty.body.on(kept.text.isEmpty ? c.ink3 : c.ink),
                ),
                Row(
                  spacing: 8,
                  children: [
                    if (kept.channels.isNotEmpty)
                      NetworkRow([
                        for (final ch in all)
                          if (kept.channels.contains(ch.id)) ch.platform,
                      ]),
                    Flexible(
                      child: Text(
                        context.dayAndTime(kept.changedAt),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Ty.cap.on(c.ink3),
                      ),
                    ),
                  ],
                ),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  spacing: 6,
                  children: [
                    Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: PmIcon(
                        bad ? 'triangle-alert' : 'smartphone',
                        size: 15,
                        color: bad ? c.warn : c.brandText,
                      ),
                    ),
                    Expanded(child: Text(words, style: Ty.subM.on(bad ? c.warn : c.brandText))),
                  ],
                ),
              ],
            ),
          ),
          if (picture != null) AttachmentCover(picture, size: 64, radius: 16),
        ],
      ),
    );
  }
}

class _Draft extends StatelessWidget {
  const _Draft(this.post, {required this.onTap});

  final Post post;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, cover = post.cover;
    return PmCard(
      onTap: onTap,
      padding: const EdgeInsets.all(14),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        spacing: 12,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 8,
              children: [
                Text(
                  post.text.isEmpty ? t.noTextYet : post.text.replaceAll(RegExp(r'\s*\n\s*'), ' '),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: Ty.body.on(post.text.isEmpty ? c.ink3 : c.ink),
                ),
                Row(
                  spacing: 8,
                  children: [
                    if (post.outlets.isNotEmpty) NetworkRow(post.platforms),
                    Flexible(
                      child: Text(
                        context.dayAndTime(post.updatedAt),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Ty.cap.on(c.ink3),
                      ),
                    ),
                  ],
                ),
                if (post.byAssistant)
                  Pill(t.byAssistant, icon: 'sparkles', color: c.brandText, ground: c.soft),
                if (post.reviewState == 'changes_requested')
                  Pill(t.stateReturned, icon: 'corner-up-left', color: c.warn, ground: c.warnSoft),
              ],
            ),
          ),
          if (cover != null) Cover(cover, size: 64, radius: 16),
        ],
      ),
    );
  }
}
