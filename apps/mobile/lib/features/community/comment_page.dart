import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../plans/buy.dart';
import 'community_data.dart';
import 'community_page.dart';

/// The talk around one comment, with the answer line right above the keyboard.
class CommentPage extends ConsumerStatefulWidget {
  const CommentPage(this.id, {super.key});

  final String id;

  @override
  ConsumerState<CommentPage> createState() => _CommentPageState();
}

class _CommentPageState extends ConsumerState<CommentPage> {
  final _text = TextEditingController(), _focus = FocusNode(), _scroll = ScrollController();

  /// What was sent here and the network has not confirmed yet.
  String? _sent;
  bool _arrived = false;
  Timer? _look;
  int _looks = 0;

  @override
  void dispose() {
    _look?.cancel();
    _text.dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  Future<void> _send(Comment comment) async {
    final text = _text.text.trim();
    if (text.isEmpty) return;
    await HapticFeedback.lightImpact();
    if (!mounted) return;
    setState(() {
      _sent = text;
      _arrived = false;
      _text.clear();
    });
    _toEnd();
    try {
      await withPlan(context, ref, () => actOnComment(ref, comment.id, 'reply', message: text));
      // The network takes a moment; the tick appears when it has the answer.
      _looks = 0;
      _look = Timer.periodic(const Duration(seconds: 2), (timer) async {
        if (++_looks > 15) return timer.cancel();
        final now = await ref
            .refresh(threadProvider(widget.id).future)
            .then<List<Comment>?>((r) => r, onError: (_) => null);
        if (now?.last.reply == null || !mounted) return;
        timer.cancel();
        await HapticFeedback.mediumImpact();
        setState(() => _arrived = true);
        ref.invalidate(commentsProvider);
      });
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _sent = null;
        _text.text = text;
      });
      say(context, troubleText(context, e), bad: true);
    }
  }

  void _toEnd() => WidgetsBinding.instance.addPostFrameCallback((_) {
    if (_scroll.hasClients) {
      _scroll.animateTo(
        _scroll.position.maxScrollExtent,
        duration: Motion.push,
        curve: Motion.settle,
      );
    }
  });

  void _more(Comment comment) => showSheet<void>(context, (sheet) {
    final t = context.t;
    Future<void> run(Future<void> Function() act, String done, {bool leave = false}) async {
      Navigator.of(sheet).pop();
      try {
        await act();
        ref
          ..invalidate(commentsProvider)
          ..invalidate(threadProvider(widget.id));
        if (!mounted) return;
        say(context, done);
        if (leave) context.pop();
      } on ApiError catch (e) {
        if (mounted) say(context, troubleText(context, e), bad: true);
      }
    }

    return Column(
      children: [
        if (!comment.ours)
          PmRow(
            icon: 'check',
            title: comment.open ? t.markAnswered : t.markWaiting,
            chevron: false,
            onTap: () => run(
              () => markComments(ref, [comment.id], done: comment.open),
              comment.open ? t.answeredDone : t.waitingAgain,
              leave: comment.open,
            ),
          ),
        if (comment.postUrl case final String url)
          PmRow(
            icon: 'arrow-up-right',
            title: t.openOn(networkName(comment.platform)),
            chevron: false,
            onTap: () {
              Navigator.of(sheet).pop();
              launchUrl(Uri.parse(url), mode: LaunchMode.externalApplication);
            },
          ),
        if (comment.can('hide') && !comment.hidden)
          PmRow(
            icon: 'eye',
            title: t.hideComment,
            sub: t.hideCommentText,
            chevron: false,
            onTap: () => run(() => actOnComment(ref, comment.id, 'hide'), t.hideDone),
          ),
        if (comment.can('delete'))
          PmRow(
            icon: 'trash-2',
            title: t.deleteComment,
            titleColor: context.c.bad,
            iconColor: context.c.bad,
            iconGround: context.c.badSoft,
            chevron: false,
            onTap: () async {
              Navigator.of(sheet).pop();
              if (!await confirm(
                context,
                title: t.deleteCommentTitle,
                text: t.deleteCommentText(networkName(comment.platform)),
                yes: t.delete,
              )) {
                return;
              }
              try {
                await actOnComment(ref, comment.id, 'delete');
                ref.invalidate(commentsProvider);
                if (mounted) context.pop();
              } on ApiError catch (e) {
                if (mounted) say(context, troubleText(context, e), bad: true);
              }
            },
          ),
      ],
    );
  });

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, state = ref.watch(threadProvider(widget.id));
    final talk = state.value, comment = talk?.last;
    final replies = ref.watch(savedRepliesProvider).value ?? const [];
    final bottom = MediaQuery.viewInsetsOf(context).bottom > 0
        ? 8.0
        : MediaQuery.paddingOf(context).bottom + 12;
    return Scaffold(
      appBar: NavBar(
        title: comment == null ? '' : (comment.ours ? t.you : comment.author),
        end: comment == null
            ? null
            : RoundButton('ellipsis', label: t.more, onTap: () => _more(comment)),
      ),
      body: Column(
        children: [
          Expanded(
            child: ListView(
              controller: _scroll,
              keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
              padding: const EdgeInsets.fromLTRB(20, 8, 20, 20),
              children: [
                if (talk == null)
                  state.hasError
                      ? TroubleBox(
                          state.error!,
                          onRetry: () => ref.invalidate(threadProvider(widget.id)),
                        )
                      : const Skeleton([64, 90])
                else ...[
                  Rise(
                    child: PmCard(padding: const EdgeInsets.all(10), child: PostStrip(comment!)),
                  ),
                  const SizedBox(height: 24),
                  for (final (i, item) in talk.indexed) Rise(order: 1 + i, child: _Bubble.of(item)),
                  if (_sent ?? comment.reply case final String answer)
                    // What was just written flies up from the field.
                    Rise(
                      order: _sent == null ? 1 + talk.length : 0,
                      dy: _sent == null ? 16 : 70,
                      from: _sent == null ? 1 : .9,
                      child: _Bubble(
                        text: answer,
                        own: true,
                        foot: _sent == null || _arrived
                            ? t.sentTo(networkName(comment.platform))
                            : t.sendingTo(networkName(comment.platform)),
                        done: _sent == null || _arrived,
                      ),
                    ),
                ],
              ],
            ),
          ),
          if (comment != null &&
              comment.can('reply') &&
              _sent == null &&
              comment.reply == null) ...[
            if (replies.isNotEmpty)
              SizedBox(
                height: 50,
                child: ListView(
                  scrollDirection: Axis.horizontal,
                  padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 6),
                  children: [
                    for (final (title, body) in replies)
                      Padding(
                        padding: const EdgeInsetsDirectional.only(end: 8),
                        child: PmChip(
                          title,
                          on: false,
                          onTap: () {
                            _text.value = TextEditingValue(
                              text: body,
                              selection: TextSelection.collapsed(offset: body.length),
                            );
                            _focus.requestFocus();
                          },
                        ),
                      ),
                  ],
                ),
              ),
            Padding(
              padding: EdgeInsets.fromLTRB(16, 6, 16, bottom),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.end,
                spacing: 10,
                children: [
                  Expanded(
                    child: Container(
                      constraints: const BoxConstraints(minHeight: 48),
                      padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
                      decoration: BoxDecoration(
                        color: c.card,
                        borderRadius: BorderRadius.circular(24),
                      ),
                      child: TextField(
                        controller: _text,
                        focusNode: _focus,
                        autofocus: true,
                        minLines: 1,
                        maxLines: 5,
                        textCapitalization: TextCapitalization.sentences,
                        keyboardType: TextInputType.multiline,
                        style: Ty.body.on(c.ink),
                        decoration: InputDecoration.collapsed(
                          hintText: comment.ownName.isEmpty ? t.reply : t.replyAs(comment.ownName),
                          hintStyle: Ty.body.on(c.ink3),
                        ),
                      ),
                    ),
                  ),
                  ValueListenableBuilder(
                    valueListenable: _text,
                    builder: (_, value, _) => Press(
                      label: t.send,
                      onTap: value.text.trim().isEmpty ? null : () => _send(comment),
                      child: AnimatedOpacity(
                        duration: Motion.tab,
                        opacity: value.text.trim().isEmpty ? .45 : 1,
                        child: AnimatedScale(
                          scale: value.text.trim().isEmpty && !context.calm ? .88 : 1,
                          duration: const Duration(milliseconds: 280),
                          curve: Motion.spring,
                          child: Container(
                            width: 48,
                            height: 48,
                            alignment: Alignment.center,
                            decoration: BoxDecoration(shape: BoxShape.circle, color: c.brand),
                            child: const PmIcon('arrow-up', size: 22, color: Palette.onBrand),
                          ),
                        ),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _Bubble extends StatelessWidget {
  const _Bubble({
    required this.text,
    required this.own,
    this.foot = '',
    this.done = false,
    this.author,
  });

  factory _Bubble.of(Comment item) => _Bubble(text: item.body, own: item.ours, author: item);

  final String text, foot;
  final bool own, done;
  final Comment? author;

  @override
  Widget build(BuildContext context) {
    final c = context.c, by = author;
    const round = Radius.circular(20), corner = Radius.circular(4);
    final bubble = Column(
      crossAxisAlignment: own ? CrossAxisAlignment.end : CrossAxisAlignment.start,
      spacing: 5,
      children: [
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
          decoration: BoxDecoration(
            color: own ? c.brand : c.card,
            borderRadius: BorderRadiusDirectional.only(
              topStart: own ? round : corner,
              topEnd: own ? corner : round,
              bottomStart: round,
              bottomEnd: round,
            ),
          ),
          child: Text(text, style: Ty.body.on(own ? Palette.onBrand : c.ink)),
        ),
        Row(
          mainAxisSize: MainAxisSize.min,
          spacing: 5,
          children: [
            if (foot.isNotEmpty)
              Swap(
                from: .4,
                child: PmIcon(
                  done ? 'check' : 'clock',
                  key: ValueKey(done),
                  size: 12,
                  color: done ? c.ok : c.ink3,
                ),
              ),
            Text(by == null ? foot : context.since(by.at), style: Ty.cap.on(c.ink3)),
          ],
        ),
      ],
    );
    return Padding(
      padding: EdgeInsetsDirectional.only(bottom: 16, start: own ? 56 : 0, end: own ? 0 : 40),
      child: own
          ? Align(alignment: AlignmentDirectional.centerEnd, child: bubble)
          : Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 12,
              children: [
                Avatar(
                  url: by!.avatar,
                  name: by.author,
                  platform: by.platform,
                  size: 42,
                  ring: c.bg,
                ),
                Flexible(child: bubble),
              ],
            ),
    );
  }
}
