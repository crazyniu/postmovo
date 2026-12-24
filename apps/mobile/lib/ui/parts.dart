import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../core/api.dart';
import 'controls.dart';
import 'marks.dart';
import 'motion.dart';
import 'refresh.dart';
import 'tokens.dart';

export 'refresh.dart';

class PmCard extends StatelessWidget {
  const PmCard({
    super.key,
    required this.child,
    this.padding = const EdgeInsets.all(16),
    this.onTap,
    this.onLongPress,
    this.color,
  });

  final Widget child;
  final EdgeInsetsGeometry padding;
  final VoidCallback? onTap, onLongPress;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final card = Container(
      padding: padding,
      decoration: BoxDecoration(
        color: color ?? context.c.card,
        borderRadius: BorderRadius.circular(Radii.l),
      ),
      child: child,
    );
    return onTap == null && onLongPress == null
        ? card
        : Press(onTap: onTap, onLongPress: onLongPress, child: card);
  }
}

/// Rows in one card with a hairline between them.
class RowCard extends StatelessWidget {
  const RowCard(this.rows, {super.key, this.inset = 50});

  final List<Widget> rows;

  /// How far the line starts behind the lead.
  final double inset;

  @override
  Widget build(BuildContext context) => PmCard(
    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
    // It grows and shrinks with its rows.
    child: AnimatedSize(
      duration: context.calm ? const Duration(milliseconds: 1) : const Duration(milliseconds: 320),
      curve: Motion.glide,
      alignment: Alignment.topCenter,
      child: Column(
        children: [
          for (final (i, row) in rows.indexed) ...[
            if (i > 0)
              Rise(
                order: i,
                dy: 0,
                child: Padding(
                  padding: EdgeInsetsDirectional.only(start: inset),
                  child: Divider(height: 1, thickness: 1, color: context.c.line),
                ),
              ),
            Rise(order: i, dy: 8, child: row),
          ],
        ],
      ),
    ),
  );
}

/// Lead, title, a line below, and what stands at the end.
class PmRow extends StatelessWidget {
  const PmRow({
    super.key,
    required this.title,
    this.lead,
    this.icon,
    this.iconColor,
    this.iconGround,
    this.sub,
    this.subColor,
    this.titleColor,
    this.value,
    this.end,
    this.onTap,
    this.chevron,
    this.maxSub = 2,
  });

  final String title;
  final Widget? lead, end;
  final String? icon, sub, value;
  final Color? iconColor, iconGround, subColor, titleColor;
  final VoidCallback? onTap;
  final bool? chevron;
  final int maxSub;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    final first =
        lead ?? (icon == null ? null : IconTile(icon!, color: iconColor, ground: iconGround));
    final row = Padding(
      padding: const EdgeInsets.symmetric(vertical: 11),
      child: Row(
        children: [
          if (first != null) ...[first, const SizedBox(width: 12)],
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 1,
              children: [
                Text(
                  title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: Ty.bodyM.on(titleColor ?? c.ink),
                ),
                if (sub != null && sub!.isNotEmpty)
                  Text(
                    sub!,
                    maxLines: maxSub,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.sub.on(subColor ?? c.ink3),
                  ),
              ],
            ),
          ),
          if (value != null) ...[
            const SizedBox(width: 8),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 130),
              child: Words(
                value!,
                align: AlignmentDirectional.centerEnd,
                child: Text(
                  value!,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Ty.sub.on(c.ink3),
                ),
              ),
            ),
          ],
          if (end != null) ...[const SizedBox(width: 10), end!],
          if (chevron ?? (onTap != null && end == null)) ...[
            const SizedBox(width: 4),
            PmIcon('chevron-right', size: 18, color: c.ink3, flip: true),
          ],
        ],
      ),
    );
    return onTap == null ? row : Press(onTap: onTap, child: row);
  }
}

class Pill extends StatelessWidget {
  const Pill(this.text, {super.key, required this.color, required this.ground, this.icon});

  final String text;
  final Color color, ground;
  final String? icon;

  @override
  Widget build(BuildContext context) => Container(
    padding: EdgeInsetsDirectional.fromSTEB(icon == null ? 9 : 7, 4, 9, 4),
    decoration: BoxDecoration(color: ground, borderRadius: BorderRadius.circular(12)),
    child: Row(
      mainAxisSize: MainAxisSize.min,
      spacing: 4,
      children: [
        if (icon != null) PmIcon(icon!, size: 13, color: color),
        Flexible(
          child: Text(text, maxLines: 1, overflow: TextOverflow.ellipsis, style: Ty.capS.on(color)),
        ),
      ],
    ),
  );
}

/// The bar at the top of every page below a tab.
class NavBar extends StatelessWidget implements PreferredSizeWidget {
  const NavBar({
    super.key,
    this.title,
    this.close = false,
    this.home = false,
    this.end,
    this.onBack,
    this.sub,
  });

  final String? title, sub;

  /// Pages that came from below close; pages from the side go back.
  final bool close;

  /// The first page: there is nothing to go back to.
  final bool home;
  final Widget? end;
  final VoidCallback? onBack;

  @override
  Size get preferredSize => const Size.fromHeight(56);

  @override
  Widget build(BuildContext context) => SafeArea(
    bottom: false,
    child: SizedBox(
      height: 56,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16),
        child: NavigationToolbar(
          leading: home
              ? null
              : Center(
                  widthFactor: 1,
                  child: RoundButton(
                    close ? 'x' : 'chevron-left',
                    label: close ? context.t.close : context.t.back,
                    onTap: onBack ?? () => Navigator.of(context).maybePop(),
                  ),
                ),
          middle: title == null
              ? null
              : Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Semantics(
                      header: true,
                      child: Words(
                        title!,
                        align: Alignment.center,
                        child: Text(
                          title!,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: Ty.head.on(context.c.ink),
                        ),
                      ),
                    ),
                    if (sub != null) Text(sub!, style: Ty.cap.on(context.c.ink3)),
                  ],
                ),
          trailing: end == null ? null : Center(widthFactor: 1, child: end),
        ),
      ),
    ),
  );
}

/// A page with a bar, a scrolling body and a foot that stays.
class PmPage extends StatelessWidget {
  const PmPage({
    super.key,
    this.bar,
    required this.children,
    this.foot,
    this.gap = 16,
    this.onRefresh,
    this.controller,
    this.padding = const EdgeInsets.fromLTRB(20, 8, 20, 24),
    this.show,
  });

  final PreferredSizeWidget? bar;
  final List<Widget> children;
  final Widget? foot;
  final double gap;
  final Future<void> Function()? onRefresh;
  final ScrollController? controller;
  final EdgeInsets padding;

  /// What the page is about at the moment. When it changes, the content enters anew.
  final Object? show;

  @override
  Widget build(BuildContext context) {
    Widget body = ListView.separated(
      controller: controller,
      physics: const AlwaysScrollableScrollPhysics(parent: BouncingScrollPhysics()),
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      padding: padding.copyWith(
        bottom: padding.bottom + (foot == null ? MediaQuery.paddingOf(context).bottom : 0),
      ),
      itemCount: children.length,
      itemBuilder: (_, i) => Rise(key: ValueKey((show, i)), order: i, child: children[i]),
      separatorBuilder: (_, _) => SizedBox(height: gap),
    );
    if (onRefresh != null) body = PullToRefresh(onRefresh: onRefresh!, child: body);
    body = Stage(show: show, child: body);
    return Scaffold(
      appBar: bar,
      body: SafeArea(top: bar == null, bottom: false, child: body),
      bottomNavigationBar: foot == null ? null : Foot(child: foot!),
    );
  }
}

/// Keys at the lower edge: above the keyboard and clear of the system's bar.
class Foot extends StatelessWidget {
  const Foot({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final media = MediaQuery.of(context);
    return Padding(
      padding: EdgeInsets.fromLTRB(
        20,
        8,
        20,
        media.viewInsets.bottom > 0 ? media.viewInsets.bottom + 12 : media.padding.bottom + 16,
      ),
      child: child,
    );
  }
}

/// A panel from below with the grabber on top.
Future<T?> showSheet<T>(BuildContext context, WidgetBuilder builder, {bool scroll = true}) =>
    showModalBottomSheet<T>(
      context: context,
      useRootNavigator: true,
      isScrollControlled: true,
      useSafeArea: true,
      backgroundColor: context.c.raised,
      barrierColor: context.c.scrim,
      elevation: 0,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(Radii.sheet)),
      ),
      clipBehavior: Clip.antiAlias,
      sheetAnimationStyle: AnimationStyle(
        duration: context.calm ? const Duration(milliseconds: 1) : Motion.sheet,
        reverseDuration: context.calm
            ? const Duration(milliseconds: 1)
            : const Duration(milliseconds: 320),
        curve: Motion.glide,
        reverseCurve: Motion.glide.flipped,
      ),
      builder: (context) {
        final media = MediaQuery.of(context);
        final body = Padding(
          padding: EdgeInsets.fromLTRB(
            20,
            6,
            20,
            16 + (media.viewInsets.bottom > 0 ? media.viewInsets.bottom : media.padding.bottom),
          ),
          child: _entering(builder(context)),
        );
        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Grabber(),
            Flexible(child: scroll ? SingleChildScrollView(child: body) : body),
          ],
        );
      },
    );

/// The parts of a sheet follow each other while it comes up.
Widget _entering(Widget content) => content is! Column
    ? content
    : Column(
        key: content.key,
        mainAxisAlignment: content.mainAxisAlignment,
        mainAxisSize: content.mainAxisSize,
        crossAxisAlignment: content.crossAxisAlignment,
        spacing: content.spacing,
        children: risen(content.children),
      );

class Grabber extends StatelessWidget {
  const Grabber({super.key});

  @override
  Widget build(BuildContext context) => SizedBox(
    height: 24,
    child: Center(
      child: Container(
        width: 38,
        height: 5,
        decoration: BoxDecoration(
          color: context.c.ink3.withValues(alpha: .4),
          borderRadius: BorderRadius.circular(3),
        ),
      ),
    ),
  );
}

/// The title of a sheet with one line below it.
class SheetTitle extends StatelessWidget {
  const SheetTitle(this.title, {super.key, this.sub, this.end});

  final String title;
  final String? sub;
  final Widget? end;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: Row(
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 4,
            children: [
              Semantics(header: true, child: Text(title, style: Ty.title.on(context.c.ink))),
              if (sub != null && sub!.isNotEmpty) Text(sub!, style: Ty.sub.on(context.c.ink2)),
            ],
          ),
        ),
        ?end,
      ],
    ),
  );
}

/// Grey plates in the shape of what comes. They wait .3 s so that quick answers show no flicker.
class Skeleton extends StatefulWidget {
  const Skeleton(this.plates, {super.key, this.gap = 12});

  final List<double> plates;
  final double gap;

  @override
  State<Skeleton> createState() => _SkeletonState();
}

class _SkeletonState extends State<Skeleton> with SingleTickerProviderStateMixin {
  late final _pulse = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1100),
  );
  Timer? _wait;
  bool _shown = false;

  @override
  void initState() {
    super.initState();
    _wait = Timer(const Duration(milliseconds: 300), () {
      if (!mounted) return;
      setState(() => _shown = true);
      if (!context.calm) _pulse.repeat(reverse: true);
    });
  }

  @override
  void dispose() {
    _wait?.cancel();
    _pulse.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Semantics(
    label: context.t.loading,
    child: AnimatedOpacity(
      opacity: _shown ? 1 : 0,
      duration: Motion.tab,
      child: FadeTransition(
        opacity: Tween(begin: 1.0, end: .5).animate(_pulse),
        child: Column(
          children: [
            for (final h in widget.plates)
              Container(
                height: h,
                margin: EdgeInsets.only(bottom: widget.gap),
                decoration: BoxDecoration(
                  color: context.c.fill,
                  borderRadius: BorderRadius.circular(h < 60 ? Radii.m : Radii.l),
                ),
              ),
          ],
        ),
      ),
    ),
  );
}

/// What went wrong in one sentence.
String troubleText(BuildContext context, Object error) {
  if (error is! ApiError) return context.t.errorServer;
  if (error.linkOnX) return context.t.xLinkCosts;
  final detail = error.detail;
  if (detail != null && detail.isNotEmpty) return detail;
  return switch (error.trouble) {
    Trouble.offline => context.t.errorOffline,
    Trouble.signedOut => context.t.errorSignedOut,
    Trouble.notAllowed => context.t.errorNotAllowed,
    Trouble.gone => context.t.errorGone,
    Trouble.conflict => context.t.errorConflict,
    _ => context.t.errorServer,
  };
}

/// A place that could not load, with the way to try again.
class TroubleBox extends StatelessWidget {
  const TroubleBox(this.error, {super.key, required this.onRetry});

  final Object error;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 40),
    child: Column(
      spacing: 14,
      children: [
        IconTile('triangle-alert', color: context.c.bad, ground: context.c.badSoft, size: 48),
        Text(
          troubleText(context, error),
          textAlign: TextAlign.center,
          style: Ty.body.on(context.c.ink2),
        ),
        SmallButton(context.t.tryAgain, onTap: onRetry),
      ],
    ),
  );
}

/// Nothing here yet, and what would bring something.
class EmptyBox extends StatelessWidget {
  const EmptyBox({
    super.key,
    required this.icon,
    required this.title,
    this.text = '',
    this.action,
    this.onAction,
  });

  final String icon, title, text;
  final String? action;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 56, horizontal: 16),
    child: Column(
      children: [
        Rise.pop(child: Bob(by: 3, child: IconTile(icon, size: 60))),
        const SizedBox(height: 18),
        ...risen(from: 1, [
          Text(title, textAlign: TextAlign.center, style: Ty.title.on(context.c.ink)),
          if (text.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text(text, textAlign: TextAlign.center, style: Ty.sub.on(context.c.ink2)),
            ),
          if (action != null)
            Padding(
              padding: const EdgeInsets.only(top: 18),
              child: SmallButton(action!, onTap: onAction),
            ),
        ]),
      ],
    ),
  );
}

/// A short word at the lower edge; it goes by itself.
void say(
  BuildContext context,
  String text, {
  bool bad = false,
  String? action,
  VoidCallback? onAction,
}) {
  final c = context.c;
  if (bad) HapticFeedback.mediumImpact();
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(
      SnackBar(
        behavior: SnackBarBehavior.floating,
        elevation: 0,
        margin: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 13),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(Radii.m)),
        backgroundColor: bad ? c.badSoft : c.solid,
        duration: Duration(seconds: action == null ? 4 : 6),
        content: Row(
          spacing: 10,
          children: [
            if (bad) PmIcon('triangle-alert', size: 20, color: c.bad),
            Expanded(child: Text(text, style: Ty.subM.on(bad ? c.bad : c.onSolid))),
            if (action != null)
              GestureDetector(
                onTap: () {
                  ScaffoldMessenger.of(context).hideCurrentSnackBar();
                  onAction?.call();
                },
                child: Text(action, style: Ty.subS.on(bad ? c.bad : c.onSolid)),
              ),
          ],
        ),
      ),
    );
}

/// Asks once more before something that cannot be taken back.
Future<bool> confirm(
  BuildContext context, {
  required String title,
  required String text,
  required String yes,
  bool danger = true,
}) async =>
    await showSheet<bool>(
      context,
      (context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SheetTitle(title, sub: text),
          const SizedBox(height: 4),
          BigButton(
            yes,
            kind: danger ? Kind.danger : Kind.primary,
            onTap: () => Navigator.of(context).pop(true),
          ),
          const SizedBox(height: 4),
          BigButton(
            context.t.cancel,
            kind: Kind.ghost,
            onTap: () => Navigator.of(context).pop(false),
          ),
        ],
      ),
    ) ??
    false;

/// A whole page from below, for pages that share what the page before holds.
Route<T> risingRoute<T>(Widget page) => PageRouteBuilder<T>(
  fullscreenDialog: true,
  transitionDuration: Motion.sheet,
  reverseTransitionDuration: Motion.pop,
  pageBuilder: (_, _, _) => page,
  transitionsBuilder: (context, v, _, child) => context.calm
      ? FadeTransition(opacity: v, child: child)
      : SlideTransition(
          position: Tween(begin: const Offset(0, 1), end: Offset.zero).animate(
            CurvedAnimation(parent: v, curve: Motion.glide, reverseCurve: Motion.glide.flipped),
          ),
          child: child,
        ),
);
