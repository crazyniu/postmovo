import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'marks.dart';
import 'motion.dart';
import 'tokens.dart';

/// Everything that can be pressed gives a little: 97 % while the finger is down.
class Press extends StatefulWidget {
  const Press({super.key, required this.onTap, required this.child, this.label, this.onLongPress});

  final VoidCallback? onTap, onLongPress;
  final Widget child;
  final String? label;

  @override
  State<Press> createState() => _PressState();
}

class _PressState extends State<Press> {
  bool _down = false;

  void _set(bool down) {
    if (widget.onTap != null && mounted) setState(() => _down = down);
  }

  @override
  Widget build(BuildContext context) {
    final calm = context.calm;
    return Semantics(
      button: true,
      enabled: widget.onTap != null,
      label: widget.label,
      excludeSemantics: widget.label != null,
      onTap: widget.label == null ? null : widget.onTap,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: widget.onTap,
        onLongPress: widget.onLongPress,
        onTapDown: (_) => _set(true),
        onTapUp: (_) => _set(false),
        onTapCancel: () => _set(false),
        child: AnimatedScale(
          scale: _down && !calm ? .97 : 1,
          duration: Duration(milliseconds: _down ? 120 : 250),
          curve: _down ? Curves.easeOut : Motion.spring,
          child: AnimatedOpacity(
            opacity: _down && calm ? .7 : 1,
            duration: const Duration(milliseconds: 80),
            child: widget.child,
          ),
        ),
      ),
    );
  }
}

enum Kind { primary, soft, plain, ghost, danger, white, solid }

(Color?, Color) _paint(Kind kind, Palette c) => switch (kind) {
  Kind.primary => (c.brand, Palette.onBrand),
  Kind.soft => (c.soft, c.brandText),
  Kind.plain => (c.fill, c.ink),
  Kind.ghost => (null, c.ink2),
  Kind.danger => (c.badSoft, c.bad),
  Kind.white => (const Color(0xFFFFFFFF), const Color(0xFF3B0F8F)),
  Kind.solid => (c.solid, c.onSolid),
};

/// The wide key at the foot of a screen.
class BigButton extends StatelessWidget {
  const BigButton(
    this.label, {
    super.key,
    required this.onTap,
    this.kind = Kind.primary,
    this.busy = false,
    this.leading,
    this.outlined = false,
    this.color,
  });

  final String label;
  final VoidCallback? onTap;
  final Kind kind;
  final bool busy, outlined;
  final Widget? leading;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final (ground, ink) = _paint(kind, context.c);
    final off = onTap == null && !busy;
    return Press(
      onTap: busy ? null : onTap,
      child: AnimatedOpacity(
        opacity: off ? .45 : 1,
        duration: Motion.tab,
        child: Container(
          height: 54,
          alignment: Alignment.center,
          padding: const EdgeInsets.symmetric(horizontal: 16),
          decoration: BoxDecoration(
            color: outlined ? context.c.card : ground,
            borderRadius: BorderRadius.circular(27),
            border: outlined ? Border.all(color: context.c.line) : null,
          ),
          child: Swap(
            child: busy
                ? SizedBox.square(
                    key: const ValueKey(true),
                    dimension: 20,
                    child: CircularProgressIndicator(
                      strokeWidth: 2.5,
                      color: outlined ? context.c.ink : ink,
                    ),
                  )
                : Row(
                    key: ValueKey(label),
                    mainAxisSize: MainAxisSize.min,
                    spacing: 10,
                    children: [
                      ?leading,
                      Flexible(
                        child: FittedBox(
                          fit: BoxFit.scaleDown,
                          child: Text(
                            label,
                            maxLines: 1,
                            style: Ty.bodyS.on(color ?? (outlined ? context.c.ink : ink)),
                          ),
                        ),
                      ),
                    ],
                  ),
          ),
        ),
      ),
    );
  }
}

/// 36 high; the finger still gets 44.
class SmallButton extends StatelessWidget {
  const SmallButton(this.label, {super.key, required this.onTap, this.kind = Kind.soft, this.icon});

  final String label;
  final VoidCallback? onTap;
  final Kind kind;
  final String? icon;

  @override
  Widget build(BuildContext context) {
    final (ground, ink) = _paint(kind, context.c);
    return Press(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Container(
          height: 36,
          padding: const EdgeInsets.symmetric(horizontal: 15),
          decoration: BoxDecoration(color: ground, borderRadius: BorderRadius.circular(18)),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            spacing: 6,
            children: [
              if (icon != null) PmIcon(icon!, size: 16, color: ink),
              Text(label, style: Ty.subS.on(ink)),
            ],
          ),
        ),
      ),
    );
  }
}

/// Text that acts, without a ground.
class TextAction extends StatelessWidget {
  const TextAction(
    this.label, {
    super.key,
    required this.onTap,
    this.style,
    this.color,
    this.chevron = false,
  });

  final String label;
  final VoidCallback? onTap;
  final TextStyle? style;
  final Color? color;
  final bool chevron;

  @override
  Widget build(BuildContext context) => Press(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 4),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        spacing: 4,
        children: [
          Text(label, style: (style ?? Ty.subS).on(color ?? context.c.brandText)),
          if (chevron)
            PmIcon('chevron-right', size: 15, color: color ?? context.c.brandText, flip: true),
        ],
      ),
    ),
  );
}

/// Back, close, bell and the like.
class RoundButton extends StatelessWidget {
  const RoundButton(
    this.icon, {
    super.key,
    required this.label,
    required this.onTap,
    this.dot = false,
    this.glass = false,
  });

  final String icon, label;
  final VoidCallback? onTap;
  final bool dot, glass;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Press(
      label: label,
      onTap: onTap,
      child: Stack(
        clipBehavior: Clip.none,
        children: [
          Container(
            width: 44,
            height: 44,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: glass ? const Color(0x29FFFFFF) : c.card,
              boxShadow: glass || c.dark ? null : Shadows.card,
            ),
            child: _Ring(
              on: dot,
              child: Swap(
                child: PmIcon(
                  icon,
                  key: ValueKey(icon),
                  size: 20,
                  color: glass ? const Color(0xFFFFFFFF) : c.ink,
                  flip: icon == 'chevron-left',
                ),
              ),
            ),
          ),
          PositionedDirectional(
            end: 1,
            top: 1,
            child: AnimatedScale(
              scale: dot ? 1 : 0,
              duration: context.calm ? Duration.zero : const Duration(milliseconds: 340),
              curve: dot ? Motion.spring : Curves.easeIn,
              child: Container(
                width: 11,
                height: 11,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: c.bad,
                  border: Border.all(color: c.bg, width: 2),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class PmSwitch extends StatelessWidget {
  const PmSwitch(this.on, {super.key, required this.onChanged, required this.label});

  final bool on;
  final ValueChanged<bool>? onChanged;
  final String label;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Semantics(
      toggled: on,
      label: label,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onChanged == null
            ? null
            : () {
                HapticFeedback.selectionClick();
                onChanged!(!on);
              },
        child: Opacity(
          opacity: onChanged == null ? .5 : 1,
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 6),
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 220),
              curve: Motion.glide,
              width: 52,
              height: 32,
              padding: const EdgeInsets.all(3),
              decoration: BoxDecoration(
                color: on ? c.brand : c.fill,
                borderRadius: BorderRadius.circular(16),
              ),
              child: AnimatedAlign(
                duration: context.calm ? Duration.zero : const Duration(milliseconds: 320),
                curve: Motion.spring,
                alignment: on ? AlignmentDirectional.centerEnd : AlignmentDirectional.centerStart,
                child: Container(
                  width: 26,
                  height: 26,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: const Color(0xFFFFFFFF),
                    border: on ? null : Border.all(color: c.line),
                    boxShadow: Shadows.card,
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

/// Swings a few times when something new came, as a bell does.
class _Ring extends StatefulWidget {
  const _Ring({required this.on, required this.child});

  final bool on;
  final Widget child;

  @override
  State<_Ring> createState() => _RingState();
}

class _RingState extends State<_Ring> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(vsync: this, duration: const Duration(milliseconds: 900));

  @override
  void didUpdateWidget(_Ring old) {
    super.didUpdateWidget(old);
    if (widget.on && !old.on && !context.calm) _clock.forward(from: 0);
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: _clock,
    builder: (_, child) {
      final t = _clock.value, still = t == 0 || t == 1;
      return Transform.rotate(
        alignment: const Alignment(0, -.8),
        angle: still ? 0 : math.sin(t * math.pi * 7) * .34 * (1 - t) * (1 - t),
        child: child,
      );
    },
    child: widget.child,
  );
}

/// Two to four views side by side; the light plate glides to the chosen one.
class Segments extends StatelessWidget {
  const Segments(this.items, {super.key, required this.index, required this.onChanged});

  final List<String> items;
  final int index;
  final ValueChanged<int> onChanged;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Container(
      height: 42,
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(color: c.fill, borderRadius: BorderRadius.circular(21)),
      child: Stack(
        children: [
          AnimatedAlign(
            duration: context.calm ? Duration.zero : const Duration(milliseconds: 320),
            curve: Motion.glide,
            alignment: AlignmentDirectional(
              items.length < 2 ? 0 : -1 + 2 * index / (items.length - 1),
              0,
            ),
            child: FractionallySizedBox(
              widthFactor: 1 / items.length,
              child: Container(
                height: 34,
                decoration: BoxDecoration(
                  color: c.raised,
                  borderRadius: BorderRadius.circular(17),
                  boxShadow: c.dark ? null : Shadows.card,
                ),
              ),
            ),
          ),
          Row(
            children: [
              for (final (i, item) in items.indexed)
                Expanded(
                  child: Semantics(
                    selected: i == index,
                    button: true,
                    child: GestureDetector(
                      behavior: HitTestBehavior.opaque,
                      onTap: () {
                        if (i == index) return;
                        HapticFeedback.selectionClick();
                        onChanged(i);
                      },
                      child: Center(
                        child: Padding(
                          padding: const EdgeInsets.symmetric(horizontal: 6),
                          child: FittedBox(
                            fit: BoxFit.scaleDown,
                            child: AnimatedDefaultTextStyle(
                              duration: Motion.tab,
                              style: Ty.subS.on(i == index ? c.ink : c.ink2),
                              child: Text(item),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class PmChip extends StatelessWidget {
  const PmChip(
    this.label, {
    super.key,
    required this.on,
    required this.onTap,
    this.mark,
    this.icon,
    this.iconOnly = false,
    this.ground,
  });

  final String label;
  final bool on, iconOnly;
  final VoidCallback? onTap;

  /// Where the page itself has the colour of a card, as a sheet does.
  final Color? ground;

  /// A network, or an icon, before the words.
  final String? mark, icon;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return Press(
      label: iconOnly ? label : null,
      onTap: onTap == null
          ? null
          : () {
              HapticFeedback.selectionClick();
              onTap!();
            },
      child: AnimatedContainer(
        duration: Motion.tab,
        height: 38,
        padding: EdgeInsets.symmetric(horizontal: iconOnly ? 9 : 14),
        decoration: BoxDecoration(
          color: on ? c.solid : (ground ?? c.card),
          borderRadius: BorderRadius.circular(19),
        ),
        child: AnimatedSize(
          duration: context.calm
              ? const Duration(milliseconds: 1)
              : const Duration(milliseconds: 240),
          curve: Motion.glide,
          alignment: AlignmentDirectional.centerStart,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            spacing: 7,
            children: [
              if (mark != null) NetworkMark(mark!, size: 20),
              if (icon != null) PmIcon(icon!, size: 16, color: on ? c.onSolid : c.ink2),
              if (!iconOnly)
                AnimatedDefaultTextStyle(
                  duration: Motion.tab,
                  style: Ty.subS.on(on ? c.onSolid : c.ink2),
                  child: Text(label),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The round tick of a list with choices.
class Tick extends StatelessWidget {
  const Tick(this.on, {super.key});

  final bool on;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    return AnimatedContainer(
      duration: Motion.tab,
      width: 24,
      height: 24,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: on ? c.brand : null,
        border: on ? null : Border.all(color: c.line, width: 1.5),
      ),
      child: AnimatedScale(
        scale: on ? 1 : 0,
        duration: context.calm ? Duration.zero : Duration(milliseconds: on ? 340 : 120),
        curve: on ? Motion.spring : Curves.easeIn,
        child: const PmIcon('check', size: 15, color: Palette.onBrand),
      ),
    );
  }
}

/// A field with its name inside.
class Field extends StatefulWidget {
  const Field({
    super.key,
    required this.label,
    required this.controller,
    this.secret = false,
    this.keyboard,
    this.autofill,
    this.next = false,
    this.onDone,
    this.autofocus = false,
    this.hint,
  });

  final String label;
  final String? hint;
  final TextEditingController controller;
  final bool secret, next, autofocus;
  final TextInputType? keyboard;
  final Iterable<String>? autofill;
  final VoidCallback? onDone;

  @override
  State<Field> createState() => _FieldState();
}

class _FieldState extends State<Field> {
  final _focus = FocusNode();
  bool _shown = false;

  @override
  void initState() {
    super.initState();
    _focus.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, on = _focus.hasFocus;
    return GestureDetector(
      onTap: _focus.requestFocus,
      child: AnimatedContainer(
        duration: Motion.tab,
        constraints: const BoxConstraints(minHeight: 62),
        padding: const EdgeInsetsDirectional.only(start: 16, end: 6),
        decoration: BoxDecoration(color: c.card, borderRadius: BorderRadius.circular(Radii.m)),
        foregroundDecoration: BoxDecoration(
          borderRadius: BorderRadius.circular(Radii.m),
          border: Border.all(color: on ? c.brand : c.line, width: on ? 2 : 1),
        ),
        child: Row(
          children: [
            Expanded(
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 11),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(widget.label, style: Ty.cap.on(on ? c.brandText : c.ink3)),
                    TextField(
                      controller: widget.controller,
                      focusNode: _focus,
                      autofocus: widget.autofocus,
                      obscureText: widget.secret && !_shown,
                      autocorrect: false,
                      enableSuggestions: !widget.secret,
                      keyboardType: widget.keyboard,
                      autofillHints: widget.autofill,
                      textInputAction: widget.next ? TextInputAction.next : TextInputAction.done,
                      onSubmitted: (_) => widget.onDone?.call(),
                      style: Ty.bodyM.on(c.ink),
                      decoration: InputDecoration.collapsed(
                        hintText: widget.hint,
                        hintStyle: Ty.bodyM.on(c.ink3.withValues(alpha: .6)),
                      ),
                    ),
                  ],
                ),
              ),
            ),
            if (widget.secret)
              Press(
                label: context.t.showPassword,
                onTap: () => setState(() => _shown = !_shown),
                child: SizedBox.square(
                  dimension: 44,
                  child: Center(
                    child: PmIcon('eye', size: 20, color: _shown ? c.brandText : c.ink3),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class SearchField extends StatelessWidget {
  const SearchField({
    super.key,
    required this.controller,
    required this.hint,
    required this.onChanged,
    this.autofocus = false,
  });

  final TextEditingController controller;
  final String hint;
  final ValueChanged<String> onChanged;
  final bool autofocus;

  @override
  Widget build(BuildContext context) => Container(
    height: 44,
    padding: const EdgeInsets.symmetric(horizontal: 14),
    decoration: BoxDecoration(color: context.c.fill, borderRadius: BorderRadius.circular(22)),
    child: Row(
      spacing: 9,
      children: [
        PmIcon('search', size: 18, color: context.c.ink3),
        Expanded(
          child: TextField(
            controller: controller,
            autofocus: autofocus,
            onChanged: onChanged,
            textInputAction: TextInputAction.search,
            style: Ty.bodyM.on(context.c.ink),
            decoration: InputDecoration.collapsed(
              hintText: hint,
              hintStyle: Ty.bodyM.on(context.c.ink3),
            ),
          ),
        ),
      ],
    ),
  );
}
