import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/shell.dart';
import '../../ui/tab_header.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import '../posts/post_page.dart';
import '../posts/posts_data.dart';
import 'community_data.dart';

enum _View { waiting, all, byPost }

/// Comments of every channel; what still waits for an answer comes first.
class CommunityPage extends ConsumerStatefulWidget {
  const CommunityPage({super.key});

  @override
  ConsumerState<CommunityPage> createState() => _CommunityPageState();
}

class _CommunityPageState extends ConsumerState<CommunityPage> {
  _View _view = _View.waiting;
  final _search = TextEditingController();
  final _done = <String>{};
  bool _searching = false;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _refresh() async {
    _done.clear();
    ref
      ..invalidate(commentsProvider)
      ..invalidate(savedRepliesProvider);
    await ref
        .read(commentsProvider(_view == _View.waiting).future)
        .then<void>((_) {}, onError: (_) {});
  }

  /// Ticks a comment off; the word at the foot takes it back.
  Future<void> _finish(Comment comment) async {
    final t = context.t;
    await HapticFeedback.lightImpact();
    setState(() => _done.add(comment.id));
    try {
      await markComments(ref, [comment.id], done: true);
      if (!mounted) return;
      say(
        context,
        t.answeredDone,
        action: t.undo,
        onAction: () async {
          setState(() => _done.remove(comment.id));
          try {
            await markComments(ref, [comment.id], done: false);
            ref.invalidate(commentsProvider);
          } on ApiError catch (e) {
            if (!mounted) return;
            setState(() => _done.add(comment.id));
            say(context, troubleText(context, e), bad: true);
          }
        },
      );
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _done.remove(comment.id));
      say(context, troubleText(context, e), bad: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, waiting = ref.watch(commentsProvider(true));
    final state = _view == _View.waiting ? waiting : ref.watch(commentsProvider(false));
    final open = waiting.value?.items.where((c) => !_done.contains(c.id)).length;
    final word = _search.text.trim().toLowerCase();
    final items = [
      for (final c in state.value?.items ?? const <Comment>[])
        if (word.isEmpty || '${c.author} ${c.body} ${c.postText}'.toLowerCase().contains(word)) c,
    ];
    // A card that was ticked off stays in the list while it folds away.
    bool gone(Comment c) => _view == _View.waiting && _done.contains(c.id);
    final channels = ref.watch(channelsProvider).value ?? const [];
    final troubled = channels
        .where((ch) => state.value?.troubled.contains(ch.id) ?? false)
        .toList();
    return SafeArea(
      bottom: false,
      child: Column(
        children: [
          TabHeader(
            title: t.tabCommunity,
            sub: open == null ? null : t.waitingForAnswer(open),
            action: RoundButton(
              _searching ? 'x' : 'search',
              label: t.search,
              onTap: () => setState(() {
                _searching = !_searching;
                _search.clear();
              }),
            ),
          ),
          Expanded(
            child: PullToRefresh(
              onRefresh: _refresh,
              child: Stage(
                show: (_view, state.value == null),
                child: ListView(
                  physics: const AlwaysScrollableScrollPhysics(parent: BouncingScrollPhysics()),
                  keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
                  padding: EdgeInsets.fromLTRB(20, 8, 20, barSpace(context) + 16),
                  children: [
                    Reveal(
                      child: _searching
                          ? SearchField(
                              controller: _search,
                              hint: t.search,
                              autofocus: true,
                              onChanged: (_) => setState(() {}),
                            )
                          : SizedBox(
                              width: double.infinity,
                              child: Wrap(
                                spacing: 8,
                                children: [
                                  for (final (view, name) in [
                                    (
                                      _View.waiting,
                                      open == null || open == 0 ? t.waiting : '${t.waiting} $open',
                                    ),
                                    (_View.all, t.all),
                                    (_View.byPost, t.byPost),
                                  ])
                                    PmChip(
                                      name,
                                      on: _view == view,
                                      onTap: () => setState(() => _view = view),
                                    ),
                                ],
                              ),
                            ),
                    ),
                    const SizedBox(height: 16),
                    for (final ch in troubled)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 12),
                        child: PmCard(
                          color: context.c.warnSoft,
                          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
                          child: Row(
                            spacing: 10,
                            children: [
                              NetworkMark(ch.platform, size: 22),
                              Expanded(
                                child: Text(
                                  t.commentsClosed(networkName(ch.platform)),
                                  style: Ty.sub.on(context.c.warn),
                                ),
                              ),
                              SmallButton(
                                t.signIn,
                                onTap: () => context.push('/channels/${ch.id}/sign-in'),
                              ),
                            ],
                          ),
                        ),
                      ),
                    if (state.value == null)
                      state.hasError
                          ? TroubleBox(state.error!, onRetry: _refresh)
                          : const Skeleton([150, 150, 150])
                    else if (items.every(gone))
                      EmptyBox(
                        icon: _view == _View.waiting ? 'circle-check' : 'message-circle',
                        title: word.isNotEmpty
                            ? t.nothingFound
                            : (_view == _View.waiting ? t.allAnswered : t.noComments),
                        text: word.isNotEmpty
                            ? ''
                            : (_view == _View.waiting ? t.allAnsweredText : t.noCommentsText),
                      )
                    else if (_view == _View.byPost)
                      _ByPost(items, onAll: () => setState(() => _view = _View.all))
                    else
                      for (final (i, comment) in items.indexed)
                        Rise(
                          key: ValueKey(comment.id),
                          order: i,
                          child: _Leaving(
                            gone: gone(comment),
                            child: CommentCard(
                              comment,
                              onDone: comment.open && !_done.contains(comment.id)
                                  ? () => _finish(comment)
                                  : null,
                            ),
                          ),
                        ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Folds away a card that is dealt with.
class _Leaving extends StatelessWidget {
  const _Leaving({required this.gone, required this.child});

  final bool gone;
  final Widget child;

  @override
  Widget build(BuildContext context) => Reveal(
    aside: true,
    child: gone ? null : Padding(padding: const EdgeInsets.only(bottom: 10), child: child),
  );
}

class CommentCard extends ConsumerStatefulWidget {
  const CommentCard(this.comment, {super.key, this.onDone, this.bare = false});

  final Comment comment;
  final VoidCallback? onDone;

  /// Inside the card of its post, without the picture.
  final bool bare;

  @override
  ConsumerState<CommentCard> createState() => _CommentCardState();
}

class _CommentCardState extends ConsumerState<CommentCard> {
  late bool _liked = widget.comment.liked;

  Future<void> _like() async {
    final action = _liked ? 'unlike' : 'like';
    await HapticFeedback.lightImpact();
    setState(() => _liked = !_liked);
    try {
      await actOnComment(ref, widget.comment.id, action);
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _liked = !_liked);
      say(context, troubleText(context, e), bad: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, item = widget.comment;
    void open() => context.push('/community/${item.id}');
    Widget small(String icon, String label, Color color, VoidCallback onTap) => Press(
      label: label,
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Container(
          width: 36,
          height: 36,
          alignment: Alignment.center,
          decoration: BoxDecoration(shape: BoxShape.circle, color: c.fill),
          child: Pop(
            value: color,
            size: icon == 'heart' && _liked ? 1.4 : 1,
            child: PmIcon(icon, size: 18, color: color),
          ),
        ),
      ),
    );
    final body = Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 12,
      children: [
        Avatar(
          url: item.avatar,
          name: item.author,
          platform: item.platform,
          size: 42,
          ring: c.card,
        ),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                spacing: 6,
                children: [
                  Flexible(
                    child: Text(
                      item.ours ? t.you : item.author,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Ty.subS.on(c.ink),
                    ),
                  ),
                  Text(context.since(item.at), style: Ty.cap.on(c.ink3)),
                  if (item.open)
                    Container(
                      width: 8,
                      height: 8,
                      margin: const EdgeInsetsDirectional.only(start: 2),
                      decoration: BoxDecoration(shape: BoxShape.circle, color: c.brand),
                    ),
                ],
              ),
              const SizedBox(height: 2),
              Text(
                item.body,
                maxLines: 5,
                overflow: TextOverflow.ellipsis,
                style: Ty.body.on(c.ink),
              ),
              if (item.reply != null) ...[
                const SizedBox(height: 6),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  spacing: 6,
                  children: [
                    Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: PmIcon('corner-up-left', size: 14, color: c.ink3),
                    ),
                    Expanded(
                      child: Text(
                        item.reply!,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: Ty.sub.on(c.ink2),
                      ),
                    ),
                  ],
                ),
              ] else if (!item.ours) ...[
                const SizedBox(height: 6),
                Row(
                  spacing: 8,
                  children: [
                    if (item.can('reply')) SmallButton(t.reply, onTap: open),
                    if (item.can(_liked ? 'unlike' : 'like'))
                      small('heart', _liked ? t.unlike : t.like, _liked ? c.bad : c.ink2, _like),
                    if (widget.onDone != null)
                      small('check', t.markAnswered, c.ink2, widget.onDone!),
                  ],
                ),
              ],
            ],
          ),
        ),
        if (!widget.bare && item.postId != null) _PostThumb(item.postId!),
      ],
    );
    if (widget.bare) return Press(onTap: open, child: body);
    return PmCard(onTap: open, padding: const EdgeInsets.all(14), child: body);
  }
}

class _PostThumb extends ConsumerWidget {
  const _PostThumb(this.postId);

  final String postId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final cover = ref.watch(postProvider(postId)).value?.cover;
    return cover == null ? const SizedBox() : Cover(cover, size: 44, radius: 12);
  }
}

/// The comments under their posts, the post with the newest one first.
class _ByPost extends StatelessWidget {
  const _ByPost(this.items, {required this.onAll});

  final List<Comment> items;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final groups = <String, List<Comment>>{};
    for (final item in items) {
      (groups[item.postKey] ??= []).add(item);
    }
    final posts = groups.values.toList()..sort((a, b) => b.first.at.compareTo(a.first.at));
    return Column(
      spacing: 12,
      children: [
        for (final (i, comments) in posts.indexed)
          Rise(
            order: i,
            child: PmCard(
              padding: const EdgeInsets.all(14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                spacing: 14,
                children: [
                  PostStrip(comments.first),
                  Divider(height: 1, color: context.c.line),
                  for (final comment in comments.reversed.take(6)) CommentCard(comment, bare: true),
                  if (comments.length > 6)
                    Align(
                      alignment: AlignmentDirectional.centerStart,
                      child: SmallButton(context.t.moreComments(comments.length - 6), onTap: onAll),
                    ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}

/// The post a comment is on, in one line. Opens it.
class PostStrip extends StatelessWidget {
  const PostStrip(this.comment, {super.key});

  final Comment comment;

  @override
  Widget build(BuildContext context) => Press(
    onTap: comment.postId == null ? null : () => context.push('/post/${comment.postId}'),
    child: Row(
      spacing: 12,
      children: [
        if (comment.postId != null) _PostThumb(comment.postId!),
        Expanded(
          child: Text(
            comment.postText.isEmpty ? context.t.thePost : comment.postText,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Ty.sub.on(context.c.ink2),
          ),
        ),
        NetworkMark(comment.platform, size: 22),
      ],
    ),
  );
}
