import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/days.dart';
import '../../core/session.dart';
import '../../models/post.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/shell.dart';
import '../../ui/tab_header.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import '../compose/kept.dart';
import 'ideas_data.dart';
import 'kept_idea.dart';

/// Notes as loose cards in two columns. A line at the top takes a thought in one go.
class IdeasPage extends ConsumerStatefulWidget {
  const IdeasPage({super.key});

  @override
  ConsumerState<IdeasPage> createState() => _IdeasPageState();
}

class _IdeasPageState extends ConsumerState<IdeasPage> {
  final _quick = TextEditingController(), _search = TextEditingController();

  /// Null shows everything, "" what is in no group.
  String? _group;
  bool _searching = false, _busy = false;

  @override
  void dispose() {
    _quick.dispose();
    _search.dispose();
    super.dispose();
  }

  Future<void> _keep() async {
    final (title, body) = splitIdea(_quick.text);
    if (_busy || title.isEmpty) return;
    setState(() => _busy = true);
    final app = ProviderScope.containerOf(context);
    try {
      final workspace = await ref.read(workspaceProvider.future);
      final trouble = await keepIdea(
        app,
        KeptIdea(
          key: Outbox.newKey(),
          workspaceId: workspace.id,
          title: title,
          body: body,
          group: (_group ?? '').isEmpty ? null : _group,
        ),
      );
      _quick.clear();
      if (!mounted) return;
      FocusScope.of(context).unfocus();
      tellIdea(context, trouble);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _speak() => speakIdea(
    context,
    ProviderScope.containerOf(context),
    group: (_group ?? '').isEmpty ? null : _group,
  );

  @override
  Widget build(BuildContext context) {
    final t = context.t, state = ref.watch(ideasProvider), board = state.value;
    final group = board?.groups.where((g) => g.id == _group).firstOrNull;
    final kept = ref.watch(keptHereProvider).where((k) => k.isIdea).toList(),
        here = {for (final k in kept) ?k.id};
    final word = _search.text.trim().toLowerCase();
    final shown = [
      for (final k in kept)
        if (group == null || group.id == (k.raw['group'] ?? ''))
          if (word.isEmpty || k.text.toLowerCase().contains(word)) Idea.ofKept(k),
      for (final idea in group?.ideas ?? board?.all ?? const <Idea>[])
        if (!here.contains(idea.id))
          if (word.isEmpty || idea.text.toLowerCase().contains(word)) idea,
    ];
    return SafeArea(
      bottom: false,
      child: Column(
        children: [
          TabHeader(
            title: t.tabIdeas,
            sub: board == null
                ? null
                : t.savedCount(board.all.length + kept.where((k) => k.id == null).length),
            action: (board?.all.length ?? 0) < 4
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
          Expanded(
            child: PullToRefresh(
              onRefresh: () => ref.refresh(ideasProvider.future),
              child: Stage(
                show: (_group, board == null),
                child: ListView(
                  physics: const AlwaysScrollableScrollPhysics(parent: BouncingScrollPhysics()),
                  keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
                  padding: EdgeInsets.fromLTRB(0, 8, 0, barSpace(context) + 16),
                  children: [
                    if (_searching || ref.watch(canWriteProvider))
                      Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 20),
                        child: Reveal(
                          child: _searching
                              ? SearchField(
                                  controller: _search,
                                  hint: t.searchIdeas,
                                  autofocus: true,
                                  onChanged: (_) => setState(() {}),
                                )
                              : _Quick(
                                  controller: _quick,
                                  busy: _busy,
                                  onSave: _keep,
                                  onSpeak: _speak,
                                ),
                        ),
                      ),
                    if (board != null && board.groups.length > 1)
                      SizedBox(
                        height: 62,
                        child: ListView(
                          scrollDirection: Axis.horizontal,
                          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 12),
                          children: [
                            PmChip(
                              t.all,
                              on: _group == null,
                              onTap: () => setState(() => _group = null),
                            ),
                            for (final g in board.groups)
                              Padding(
                                padding: const EdgeInsetsDirectional.only(start: 8),
                                child: PmChip(
                                  [
                                    g.id.isEmpty ? t.unsorted : g.name,
                                    if (g.ideas.isNotEmpty) '${g.ideas.length}',
                                  ].join(' '),
                                  on: _group == g.id,
                                  onTap: () => setState(() => _group = g.id),
                                ),
                              ),
                          ],
                        ),
                      )
                    else
                      const SizedBox(height: 16),
                    Padding(
                      padding: const EdgeInsets.symmetric(horizontal: 20),
                      child: board == null && kept.isEmpty
                          ? state.hasError
                                ? TroubleBox(
                                    state.error!,
                                    onRetry: () => ref.invalidate(ideasProvider),
                                  )
                                : const Skeleton([150, 120, 180])
                          : shown.isEmpty
                          ? EmptyBox(
                              icon: 'lightbulb',
                              title: word.isEmpty ? t.noIdeas : t.nothingFound,
                              text: word.isEmpty ? t.noIdeasText : '',
                            )
                          : _Columns(board: board ?? const IdeaBoard([], [], {}), ideas: shown),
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

class _Quick extends StatelessWidget {
  const _Quick({
    required this.controller,
    required this.busy,
    required this.onSave,
    required this.onSpeak,
  });

  final TextEditingController controller;
  final bool busy;
  final VoidCallback onSave, onSpeak;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Container(
      constraints: const BoxConstraints(minHeight: 56),
      padding: const EdgeInsetsDirectional.only(start: 18, end: 6),
      decoration: BoxDecoration(color: c.card, borderRadius: BorderRadius.circular(28)),
      child: Row(
        children: [
          Expanded(
            child: TextField(
              controller: controller,
              minLines: 1,
              maxLines: 6,
              textCapitalization: TextCapitalization.sentences,
              keyboardType: TextInputType.multiline,
              style: Ty.body.on(c.ink),
              decoration: InputDecoration.collapsed(
                hintText: context.t.onYourMind,
                hintStyle: Ty.body.on(c.ink3),
              ),
            ),
          ),
          const SizedBox(width: 8),
          ValueListenableBuilder(
            valueListenable: controller,
            builder: (_, value, _) {
              final ready = value.text.trim().isNotEmpty;
              return Press(
                label: ready ? context.t.saveIdea : context.t.speakIt,
                onTap: busy ? null : (ready ? onSave : onSpeak),
                child: AnimatedContainer(
                  duration: Motion.tab,
                  width: 44,
                  height: 44,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: ready ? c.brand : c.soft,
                  ),
                  child: Swap(
                    from: .5,
                    child: busy
                        ? const SizedBox.square(
                            key: ValueKey(0),
                            dimension: 18,
                            child: CircularProgressIndicator(
                              strokeWidth: 2.5,
                              color: Palette.onBrand,
                            ),
                          )
                        : PmIcon(
                            ready ? 'arrow-up' : 'mic',
                            key: ValueKey(ready),
                            size: 20,
                            color: ready ? Palette.onBrand : c.brandText,
                          ),
                  ),
                ),
              );
            },
          ),
        ],
      ),
    );
  }
}

/// Each card goes to the shorter column.
class _Columns extends StatelessWidget {
  const _Columns({required this.board, required this.ideas});

  final IdeaBoard board;
  final List<Idea> ideas;

  @override
  Widget build(BuildContext context) {
    final columns = [<Widget>[], <Widget>[]], heights = [0.0, 0.0], now = DateTime.now();
    for (final (order, idea) in ideas.indexed) {
      final cover = board.cover(idea), i = heights[0] <= heights[1] ? 0 : 1;
      final length = idea.title.length + idea.body.length;
      heights[i] += (cover == null ? 60 : 210) + 22.0 * (length / 20).ceil().clamp(1, 6) + 12;
      final card = _Card(idea, cover: cover, tinted: cover == null && columns[i].length.isOdd);
      // One that was kept this moment springs in, the others came with the page.
      columns[i].add(
        now.difference(idea.createdAt).inSeconds < 6
            ? Rise.pop(key: ValueKey(idea.id), always: true, child: card)
            : Rise(key: ValueKey(idea.id), order: order, child: card),
      );
    }
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      spacing: 12,
      children: [
        for (final cards in columns) Expanded(child: Column(spacing: 12, children: cards)),
      ],
    );
  }
}

class _Card extends StatelessWidget {
  const _Card(this.idea, {required this.cover, required this.tinted});

  final Idea idea;
  final Media? cover;
  final bool tinted;

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, big = idea.title.isNotEmpty && idea.body.isNotEmpty;
    return Press(
      onTap: () => context.push('/ideas/${idea.id}'),
      child: Container(
        width: double.infinity,
        clipBehavior: Clip.antiAlias,
        decoration: BoxDecoration(
          color: tinted ? c.soft : c.card,
          borderRadius: BorderRadius.circular(Radii.l),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (cover != null) AspectRatio(aspectRatio: 1.17, child: Cover.fill(cover!)),
            Padding(
              padding: const EdgeInsets.all(14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  if (idea.title.isNotEmpty)
                    Text(
                      idea.title,
                      maxLines: 5,
                      overflow: TextOverflow.ellipsis,
                      style: (big ? Ty.head : Ty.body).on(c.ink),
                    ),
                  if (idea.body.isNotEmpty) ...[
                    if (idea.title.isNotEmpty) const SizedBox(height: 4),
                    Text(
                      idea.body,
                      maxLines: idea.title.isEmpty ? 6 : 3,
                      overflow: TextOverflow.ellipsis,
                      style: Ty.sub.on(c.ink2),
                    ),
                  ],
                  if (idea.text.isNotEmpty) const SizedBox(height: 8),
                  Text(
                    [
                      context.dayWord(idea.createdAt),
                      if (idea.postId != null) t.becamePost,
                    ].join('  ·  '),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.cap.on(tinted ? c.brandText : c.ink3),
                  ),
                  if (idea.kept case final Kept kept) ...[
                    const SizedBox(height: 6),
                    Row(
                      spacing: 5,
                      children: [
                        PmIcon(
                          kept.asks ? 'triangle-alert' : 'smartphone',
                          size: 14,
                          color: kept.asks ? c.warn : c.brandText,
                        ),
                        Flexible(
                          child: Text(
                            (kept.refused ?? '').isNotEmpty ? kept.refused! : t.onThisPhone,
                            maxLines: 3,
                            overflow: TextOverflow.ellipsis,
                            style: Ty.cap.on(kept.asks ? c.warn : c.brandText),
                          ),
                        ),
                      ],
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
