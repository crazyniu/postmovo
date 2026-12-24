import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import '../posts/posts_data.dart';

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

  @override
  Widget build(BuildContext context) {
    final t = context.t, drafts = ref.watch(draftsProvider), all = drafts.value;
    final word = _search.text.trim().toLowerCase();
    final shown = [
      for (final p in all ?? const <Post>[])
        if (!_gone.contains(p.id) && (word.isEmpty || p.text.toLowerCase().contains(word))) p,
    ];
    return PmPage(
      gap: 12,
      onRefresh: () => ref.refresh(draftsProvider.future),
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
        if (_searching)
          SearchField(
            controller: _search,
            hint: t.search,
            autofocus: true,
            onChanged: (_) => setState(() {}),
          ),
        if (all == null)
          drafts.hasError
              ? TroubleBox(drafts.error!, onRetry: () => ref.invalidate(draftsProvider))
              : const Skeleton([110, 110, 110])
        else if (shown.isEmpty)
          EmptyBox(
            icon: 'pencil',
            title: word.isEmpty ? t.noDrafts : t.nothingFound,
            text: word.isEmpty ? t.noDraftsText : '',
          )
        else
          for (final post in shown)
            Dismissible(
              key: ValueKey(post.id),
              direction: DismissDirection.endToStart,
              confirmDismiss: (_) => _delete(post),
              onDismissed: (_) {
                setState(() => _gone.add(post.id));
                ref.invalidate(draftsProvider);
              },
              background: Container(
                alignment: AlignmentDirectional.centerEnd,
                padding: const EdgeInsets.symmetric(horizontal: 24),
                decoration: BoxDecoration(
                  color: context.c.badSoft,
                  borderRadius: BorderRadius.circular(Radii.l),
                ),
                child: PmIcon('trash-2', size: 22, color: context.c.bad),
              ),
              child: _Draft(post, onTap: () => context.push('/compose/${post.id}')),
            ),
      ],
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
