import 'package:material_ui/material_ui.dart';

import '../l10n/strings.dart';

/// The colours of the design file ("PostMovo App", page 组件), light and dark.
@immutable
class Palette extends ThemeExtension<Palette> {
  const Palette({
    required this.bg,
    required this.card,
    required this.raised,
    required this.fill,
    required this.line,
    required this.ink,
    required this.ink2,
    required this.ink3,
    required this.brand,
    required this.brandText,
    required this.soft,
    required this.trail,
    required this.ok,
    required this.okSoft,
    required this.warn,
    required this.warnSoft,
    required this.bad,
    required this.badSoft,
    required this.scrim,
    required this.solid,
    required this.onSolid,
    required this.dark,
  });

  final Color bg, card, raised, fill, line, ink, ink2, ink3, brand, brandText, soft, trail;
  final Color ok, okSoft, warn, warnSoft, bad, badSoft, scrim, solid, onSolid;
  final bool dark;

  static const onBrand = Color(0xFFFFFFFF);

  /// The purple sky behind the paper plane.
  static const sky = LinearGradient(
    begin: Alignment(-.35, -1),
    end: Alignment(.35, 1),
    colors: [Color(0xFF7C3AED), Color(0xFF5F27D0), Color(0xFF35108A)],
    stops: [0, .5, 1],
  );
  static const skyTrail = Color(0xFFF0ABFC);

  /// The ground of the system's launch screen and of the curtain that follows it.
  static const launch = Color(0xFF612BD3);

  static const light = Palette(
    bg: Color(0xFFF6F5FA),
    card: Color(0xFFFFFFFF),
    raised: Color(0xFFFFFFFF),
    fill: Color(0xFFECE9F4),
    line: Color(0xFFE5E1EF),
    ink: Color(0xFF17122B),
    ink2: Color(0xFF5F5876),
    ink3: Color(0xFF6B657F),
    brand: Color(0xFF612BD3),
    brandText: Color(0xFF612BD3),
    soft: Color(0xFFEEE7FC),
    trail: Color(0xFFD65CFB),
    ok: Color(0xFF12794F),
    okSoft: Color(0xFFDDF4E8),
    warn: Color(0xFF9A5200),
    warnSoft: Color(0xFFFDEFD8),
    bad: Color(0xFFC22B45),
    badSoft: Color(0xFFFCE6EA),
    scrim: Color(0x80120A26),
    solid: Color(0xFF17122B),
    onSolid: Color(0xFFFFFFFF),
    dark: false,
  );

  static const night = Palette(
    bg: Color(0xFF0D0A16),
    card: Color(0xFF181325),
    raised: Color(0xFF1E182E),
    fill: Color(0xFF2A2340),
    line: Color(0xFF302848),
    ink: Color(0xFFF6F3FF),
    ink2: Color(0xFFB3ABCB),
    ink3: Color(0xFF9A92B6),
    brand: Color(0xFF7D4BF0),
    brandText: Color(0xFFB79BFF),
    soft: Color(0xFF2C2050),
    trail: Color(0xFFE07BFF),
    ok: Color(0xFF4ADE94),
    okSoft: Color(0xFF12352A),
    warn: Color(0xFFFFC067),
    warnSoft: Color(0xFF3A2A12),
    bad: Color(0xFFFF8095),
    badSoft: Color(0xFF3F1823),
    scrim: Color(0x9E000000),
    solid: Color(0xFFF6F3FF),
    onSolid: Color(0xFF17122B),
    dark: true,
  );

  @override
  Palette copyWith() => this;

  @override
  Palette lerp(Palette? other, double t) {
    if (other == null) return this;
    Color mix(Color a, Color b) => Color.lerp(a, b, t)!;
    return Palette(
      bg: mix(bg, other.bg),
      card: mix(card, other.card),
      raised: mix(raised, other.raised),
      fill: mix(fill, other.fill),
      line: mix(line, other.line),
      ink: mix(ink, other.ink),
      ink2: mix(ink2, other.ink2),
      ink3: mix(ink3, other.ink3),
      brand: mix(brand, other.brand),
      brandText: mix(brandText, other.brandText),
      soft: mix(soft, other.soft),
      trail: mix(trail, other.trail),
      ok: mix(ok, other.ok),
      okSoft: mix(okSoft, other.okSoft),
      warn: mix(warn, other.warn),
      warnSoft: mix(warnSoft, other.warnSoft),
      bad: mix(bad, other.bad),
      badSoft: mix(badSoft, other.badSoft),
      scrim: mix(scrim, other.scrim),
      solid: mix(solid, other.solid),
      onSolid: mix(onSolid, other.onSolid),
      dark: t < .5 ? dark : other.dark,
    );
  }
}

extension LookUp on BuildContext {
  Palette get c => Theme.of(this).extension<Palette>()!;
  Strings get t => Strings.of(this);

  /// The system asks for less motion: no flights, no scaling.
  bool get calm => MediaQuery.disableAnimationsOf(this);
}

/// The text styles of the design file. The size of the line comes with the style.
abstract final class Ty {
  static TextStyle _style(
    String family,
    FontWeight weight,
    double size,
    double line,
    double track,
  ) => TextStyle(
    fontFamily: family,
    fontWeight: weight,
    fontSize: size,
    height: line / size,
    letterSpacing: size * track / 100,
    leadingDistribution: TextLeadingDistribution.even,
  );

  static final big = _style('Manrope', FontWeight.w800, 36, 42, -2.6);
  static final large = _style('Manrope', FontWeight.w800, 30, 36, -2.2);
  static final title = _style('Manrope', FontWeight.w800, 22, 28, -1.6);
  static final head = _style('Manrope', FontWeight.w700, 17, 22, -1);
  static final num = _style('Manrope', FontWeight.w800, 44, 48, -3);
  static final numS = _style('Manrope', FontWeight.w800, 26, 30, -2);
  static final body = _style('Inter', FontWeight.w400, 16, 23, -.6);
  static final bodyM = _style('Inter', FontWeight.w500, 16, 22, -.6);
  static final bodyS = _style('Inter', FontWeight.w600, 16, 22, -.8);
  static final sub = _style('Inter', FontWeight.w400, 14, 20, -.3);
  static final subM = _style('Inter', FontWeight.w500, 14, 20, -.3);
  static final subS = _style('Inter', FontWeight.w600, 14, 20, -.4);
  static final cap = _style('Inter', FontWeight.w500, 12, 16, 0);
  static final capS = _style('Inter', FontWeight.w600, 12, 16, 0);
  static final tiny = _style('Inter', FontWeight.w600, 10.5, 13, .2);
}

extension Ink on TextStyle {
  TextStyle on(Color color) => copyWith(color: color);
}

abstract final class Radii {
  static const s = 10.0, m = 16.0, l = 22.0, xl = 26.0, sheet = 32.0;
}

abstract final class Motion {
  static const push = Duration(milliseconds: 380);
  static const pop = Duration(milliseconds: 340);
  static const sheet = Duration(milliseconds: 420);
  static const tab = Duration(milliseconds: 160);
  static const swap = Duration(milliseconds: 500);
  static const glide = Cubic(.32, .72, 0, 1);
  static const settle = Cubic(.16, 1, .3, 1);

  /// A light spring, about a third of overshoot.
  static const spring = Cubic(.34, 1.36, .64, 1);
}

abstract final class Shadows {
  static const _ink = Color(0xFF170D38);
  static final card = [
    BoxShadow(color: _ink.withValues(alpha: .05), blurRadius: 2, offset: const Offset(0, 1)),
    BoxShadow(color: _ink.withValues(alpha: .05), blurRadius: 14, offset: const Offset(0, 4)),
  ];
  static final float = [
    BoxShadow(color: _ink.withValues(alpha: .08), blurRadius: 6, offset: const Offset(0, 2)),
    BoxShadow(color: _ink.withValues(alpha: .16), blurRadius: 32, offset: const Offset(0, 12)),
  ];
}

ThemeData themeOf(Palette p) {
  final scheme =
      ColorScheme.fromSeed(
        seedColor: p.brand,
        brightness: p.dark ? Brightness.dark : Brightness.light,
      ).copyWith(
        primary: p.brand,
        onPrimary: Palette.onBrand,
        surface: p.bg,
        onSurface: p.ink,
        error: p.bad,
      );
  return ThemeData(
    colorScheme: scheme,
    scaffoldBackgroundColor: p.bg,
    fontFamily: 'Inter',
    splashFactory: NoSplash.splashFactory,
    highlightColor: Colors.transparent,
    textSelectionTheme: TextSelectionThemeData(
      cursorColor: p.brand,
      selectionColor: p.brand.withValues(alpha: .22),
      selectionHandleColor: p.brand,
    ),
    extensions: [p],
  );
}
