import 'dart:math' as math;

import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api.dart';
import '../../core/browser_sign_in.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/plane.dart';
import '../../ui/tokens.dart';

class WelcomePage extends StatelessWidget {
  const WelcomePage({super.key});

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return Scaffold(
      body: CustomScrollView(
        slivers: [
          SliverFillRemaining(
            hasScrollBody: false,
            child: Column(
              children: [
                // The picture gives way on short phones, never the keys.
                Expanded(
                  child: Container(
                    constraints: const BoxConstraints(minHeight: 300, minWidth: double.infinity),
                    color: c.soft,
                    padding: EdgeInsets.only(top: MediaQuery.paddingOf(context).top),
                    alignment: Alignment.center,
                    child: const _Scene(),
                  ),
                ),
                Padding(
                  padding: EdgeInsets.fromLTRB(
                    20,
                    24,
                    20,
                    16 + MediaQuery.paddingOf(context).bottom,
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      FittedBox(
                        fit: BoxFit.scaleDown,
                        alignment: AlignmentDirectional.centerStart,
                        child: Text(t.welcomeTitle, style: Ty.large.on(c.ink)),
                      ),
                      const SizedBox(height: 8),
                      Text(t.welcomeText, style: Ty.body.on(c.ink2)),
                      const SizedBox(height: 18),
                      const _Ways(),
                      const SizedBox(height: 12),
                      const LegalLine(),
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

/// The ways in. Apple stands first on the iPhone, as the App Store asks; Android has
/// Google and e-mail only.
class _Ways extends ConsumerStatefulWidget {
  const _Ways();

  @override
  ConsumerState<_Ways> createState() => _WaysState();
}

/// Signs in with [provider]. False means Apple hid an address nobody here knows yet.
Future<bool> continueWith(
  BuildContext context,
  WidgetRef ref,
  String provider, {
  bool signup = false,
}) async {
  try {
    final api = ref.read(apiProvider), answer = await browserSignIn(api, provider, signup: signup);
    if (answer == null) return true;
    final token = answer['token'] as String;
    if ((answer['user'] as Json?)?['legal_acceptance_required'] == true) {
      // The line below these keys says so.
      final own = Api(token: token, onSignedOut: () {});
      await own.post('/auth/legal-acceptance', {'accepted_legal': true});
    }
    await ref.read(sessionProvider.notifier).signIn(token);
  } on ApiError catch (e) {
    if (e.trouble == Trouble.conflict && !signup) return false;
    if (context.mounted) say(context, troubleText(context, e), bad: true);
  }
  return true;
}

class _WaysState extends ConsumerState<_Ways> {
  String? _busy;

  Future<void> _go(String provider) async {
    if (_busy != null) return;
    setState(() => _busy = provider);
    final known = await continueWith(context, ref, provider);
    if (!mounted) return;
    setState(() => _busy = null);
    if (!known) await context.push('/welcome/before');
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, apple = defaultTargetPlatform == TargetPlatform.iOS;
    final googleMark = SvgPicture.asset('assets/brand/google.svg', width: 20);
    final email = BigButton(
      apple ? t.email : t.continueEmail,
      outlined: true,
      leading: const PmIcon('mail', size: 20),
      onTap: () => context.push('/welcome/email'),
    );
    if (!apple) {
      return Column(
        spacing: 10,
        children: [
          BigButton(
            t.continueGoogle,
            kind: Kind.solid,
            leading: googleMark,
            busy: _busy != null,
            onTap: () => _go('google'),
          ),
          email,
        ],
      );
    }
    return Column(
      spacing: 10,
      children: [
        BigButton(
          t.continueApple,
          kind: Kind.solid,
          leading: SvgPicture.asset(
            'assets/brand/apple.svg',
            height: 21,
            colorFilter: ColorFilter.mode(c.onSolid, BlendMode.srcIn),
          ),
          busy: _busy == 'apple',
          onTap: () => _go('apple'),
        ),
        Row(
          spacing: 10,
          children: [
            Expanded(
              child: BigButton(
                'Google',
                outlined: true,
                leading: googleMark,
                busy: _busy == 'google',
                onTap: () => _go('google'),
              ),
            ),
            Expanded(child: email),
          ],
        ),
      ],
    );
  }
}

/// Apple hides the address on request: then only the person knows whether they were here before.
class BeforePage extends ConsumerStatefulWidget {
  const BeforePage({super.key});

  @override
  ConsumerState<BeforePage> createState() => _BeforePageState();
}

class _BeforePageState extends ConsumerState<BeforePage> {
  bool _busy = false;

  Future<void> _join() async {
    setState(() => _busy = true);
    await continueWith(context, ref, 'apple', signup: true);
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    Widget tile(Color color, Widget mark) => Container(
      width: 76,
      height: 76,
      alignment: Alignment.center,
      decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(22)),
      child: mark,
    );
    return PmPage(
      bar: const NavBar(),
      gap: 10,
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        spacing: 10,
        children: [
          BigButton(
            t.beforeYes,
            onTap: () {
              say(context, t.beforeHow);
              context.pop();
            },
          ),
          BigButton(t.beforeNo, kind: Kind.plain, busy: _busy, onTap: _join),
        ],
      ),
      children: [
        const SizedBox(height: 60),
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          spacing: 10,
          children: [
            tile(
              c.solid,
              SvgPicture.asset(
                'assets/brand/apple.svg',
                height: 36,
                colorFilter: ColorFilter.mode(c.onSolid, BlendMode.srcIn),
              ),
            ),
            SizedBox(
              width: 50,
              height: 4,
              child: CustomPaint(
                painter: TrailPainter(
                  (s) => Path()
                    ..moveTo(0, s.height / 2)
                    ..lineTo(s.width, s.height / 2),
                  color: c.trail,
                ),
              ),
            ),
            const PlaneDisc(size: 76),
          ],
        ),
        const SizedBox(height: 30),
        Text(t.beforeTitle, textAlign: TextAlign.center, style: Ty.large.on(c.ink)),
        Text(t.beforeText, textAlign: TextAlign.center, style: Ty.body.on(c.ink2)),
      ],
    );
  }
}

/// "By continuing you accept the Terms and the Privacy Policy", both names open their page.
class LegalLine extends StatefulWidget {
  const LegalLine({super.key});

  @override
  State<LegalLine> createState() => _LegalLineState();
}

class _LegalLineState extends State<LegalLine> {
  late final _terms = TapGestureRecognizer()..onTap = () => _open('terms');
  late final _privacy = TapGestureRecognizer()..onTap = () => _open('privacy');

  void _open(String page) =>
      launchUrl(Uri.parse('https://postmovo.com/$page'), mode: LaunchMode.inAppBrowserView);

  @override
  void dispose() {
    _terms.dispose();
    _privacy.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t,
        link = TextStyle(color: context.c.ink2, decoration: TextDecoration.underline);
    // The sentence marks the two places as {terms} and {privacy}, in the order each language needs.
    final parts = t
        .legalLine('\u0001', '\u0002')
        .split(RegExp('(?=[\u0001\u0002])|(?<=[\u0001\u0002])'));
    return Text.rich(
      TextSpan(
        children: [
          for (final part in parts)
            switch (part) {
              '\u0001' => TextSpan(text: t.terms, style: link, recognizer: _terms),
              '\u0002' => TextSpan(text: t.privacyPolicy, style: link, recognizer: _privacy),
              _ => TextSpan(text: part),
            },
        ],
      ),
      textAlign: TextAlign.center,
      style: Ty.cap.on(context.c.ink3),
    );
  }
}

/// One post in the middle and the networks it goes to, drawn for 402 x 400.
class _Scene extends StatelessWidget {
  const _Scene();

  static Path _trails(Size s) => Path()
    ..moveTo(60, 136)
    ..relativeCubicTo(40, -50, 60, -60, 90, -50)
    ..moveTo(290, 60)
    ..relativeCubicTo(30, -16, 56, 0, 70, 30)
    ..moveTo(62, 230)
    ..relativeCubicTo(-10, 40, 10, 70, 50, 76)
    ..moveTo(290, 312)
    ..relativeCubicTo(30, 0, 54, -20, 56, -60);

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    Widget net(String name, double x, double y, double size, int order) => Positioned(
      left: x,
      top: y,
      child: _Bob(
        order: order,
        child: NetworkMark(name, size: size),
      ),
    );
    return FittedBox(
      fit: BoxFit.scaleDown,
      alignment: Alignment.bottomCenter,
      child: SizedBox(
        width: 402,
        height: 400,
        child: Stack(
          children: [
            Positioned.fill(
              child: CustomPaint(painter: TrailPainter(_trails, color: c.trail)),
            ),
            Positioned(
              left: 103,
              top: 50,
              child: Container(
                width: 196,
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(26),
                  boxShadow: Shadows.float,
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    ClipRRect(
                      borderRadius: BorderRadius.circular(18),
                      child: Image.asset(
                        'assets/photos/welcome.webp',
                        width: 172,
                        height: 172,
                        fit: BoxFit.cover,
                        excludeFromSemantics: true,
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(4, 12, 4, 6),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(context.t.sceneTitle, maxLines: 2, style: Ty.subS.on(c.ink)),
                          Text(context.t.sceneText, maxLines: 1, style: Ty.sub.on(c.ink3)),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
            net('instagram', 26, 110, 58, 0),
            net('tiktok', 334, 96, 50, 1),
            net('linkedin', 38, 192, 46, 2),
            net('threads', 318, 200, 58, 3),
            net('youtube', 84, 324, 50, 4),
            net('bluesky', 272, 328, 46, 5),
          ],
        ),
      ),
    );
  }
}

/// The marks float a few pixels up and down, each in its own time.
class _Bob extends StatefulWidget {
  const _Bob({required this.order, required this.child});

  final int order;
  final Widget child;

  @override
  State<_Bob> createState() => _BobState();
}

class _BobState extends State<_Bob> with SingleTickerProviderStateMixin {
  late final _clock = AnimationController(
    vsync: this,
    duration: Duration(milliseconds: 3400 + widget.order * 260),
  );

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (context.calm) {
      _clock.stop();
    } else if (!_clock.isAnimating) {
      _clock.repeat();
    }
  }

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: _clock,
    builder: (_, child) => Transform.translate(
      offset: Offset(0, 5 * math.sin((_clock.value + widget.order / 6) * 2 * math.pi)),
      child: child,
    ),
    child: widget.child,
  );
}
