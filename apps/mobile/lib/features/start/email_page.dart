import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'welcome_page.dart';

/// What the code page needs to know: a new address to prove, or the second step of a sign-in.
class CodeRequest {
  const CodeRequest.address({required this.id, required this.email}) : mfaToken = null;
  const CodeRequest.second({required String token}) : mfaToken = token, id = '', email = '';

  final String id, email;
  final String? mfaToken;
}

/// Goes on with whatever the server asks for next, or signs in.
Future<void> takeAnswer(BuildContext context, WidgetRef ref, Json answer) async {
  if (answer['requires_mfa'] == true) {
    await context.push(
      '/welcome/code',
      extra: CodeRequest.second(token: answer['mfa_token'] as String),
    );
  } else if (answer['requires_email_verification'] == true) {
    await context.push(
      '/welcome/code',
      extra: CodeRequest.address(
        id: answer['email_verification_id'] as String? ?? '',
        email: answer['email_verification_email'] as String? ?? '',
      ),
    );
  } else {
    TextInput.finishAutofillContext();
    await ref.read(sessionProvider.notifier).signIn(answer['token'] as String);
  }
}

class EmailPage extends ConsumerStatefulWidget {
  const EmailPage({super.key, this.join = false, this.email});

  final bool join;

  /// Typed already on the other of the two pages.
  final String? email;

  @override
  ConsumerState<EmailPage> createState() => _EmailPageState();
}

class _EmailPageState extends ConsumerState<EmailPage> {
  late final _email = TextEditingController(text: widget.email);
  final _password = TextEditingController();
  bool _busy = false;
  String? _wrong;

  bool get _ready => _email.text.contains('@') && _password.text.length >= (widget.join ? 8 : 1);

  @override
  void initState() {
    super.initState();
    for (final field in [_email, _password]) {
      field.addListener(() => setState(() => _wrong = null));
    }
  }

  @override
  void dispose() {
    _email.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    if (!_ready || _busy) return;
    setState(() => _busy = true);
    try {
      final body = {'email': _email.text.trim(), 'password': _password.text};
      final answer = await ref
          .read(apiProvider)
          .post(
            widget.join ? '/auth/register' : '/auth/login',
            widget.join ? {...body, 'accepted_legal': true} : body,
          );
      if (mounted) await takeAnswer(context, ref, answer);
    } on ApiError catch (e) {
      if (!mounted) return;
      HapticFeedback.mediumImpact();
      setState(
        () => _wrong = switch (e.trouble) {
          Trouble.signedOut => context.t.wrongPassword,
          Trouble.conflict when widget.join => context.t.emailTaken,
          _ => troubleText(context, e),
        },
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, join = widget.join;
    return PmPage(
      bar: const NavBar(),
      padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
      gap: 12,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 4),
          child: Text(join ? t.joinTitle : t.emailTitle, style: Ty.title.on(c.ink)),
        ),
        Shake(
          wrong: _wrong != null,
          child: AutofillGroup(
            child: Column(
              spacing: 12,
              children: [
                Field(
                  label: t.email,
                  controller: _email,
                  autofocus: _email.text.isEmpty,
                  next: true,
                  keyboard: TextInputType.emailAddress,
                  autofill: const [AutofillHints.email],
                ),
                Field(
                  label: join ? t.newPassword : t.password,
                  controller: _password,
                  autofocus: widget.email?.isNotEmpty ?? false,
                  secret: true,
                  autofill: [join ? AutofillHints.newPassword : AutofillHints.password],
                  onDone: _send,
                ),
              ],
            ),
          ),
        ),
        AnimatedSize(
          duration: Motion.tab,
          alignment: Alignment.topCenter,
          child: _wrong == null
              ? const SizedBox(width: double.infinity)
              : Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 2),
                  child: Row(
                    spacing: 8,
                    children: [
                      PmIcon('triangle-alert', size: 16, color: c.bad),
                      Expanded(child: Text(_wrong!, style: Ty.sub.on(c.bad))),
                    ],
                  ),
                ),
        ),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Flexible(
              child: TextAction(
                join ? t.haveAccount : t.newHere,
                style: Ty.subM,
                onTap: () => context.pushReplacement(
                  join ? '/welcome/email' : '/welcome/join',
                  extra: _email.text.trim(),
                ),
              ),
            ),
            if (!join)
              TextAction(
                t.forgot,
                style: Ty.subM,
                color: c.ink2,
                onTap: () => context.push('/welcome/forgot', extra: _email.text.trim()),
              ),
          ],
        ),
        BigButton(join ? t.createAccount : t.signIn, busy: _busy, onTap: _ready ? _send : null),
        if (join) const LegalLine(),
      ],
    );
  }
}

/// Six digits from the e-mail, or from the authenticator app.
class CodePage extends ConsumerStatefulWidget {
  const CodePage(this.request, {super.key});

  final CodeRequest request;

  @override
  ConsumerState<CodePage> createState() => _CodePageState();
}

class _CodePageState extends ConsumerState<CodePage> {
  final _code = TextEditingController();
  late String _id = widget.request.id;
  bool _busy = false, _recovery = false;
  String? _wrong;
  int _wait = 30;
  Timer? _clock;

  bool get _second => widget.request.mfaToken != null;

  @override
  void initState() {
    super.initState();
    _code.addListener(() {
      setState(() => _wrong = null);
      if (!_recovery && _code.text.length == 6) _send();
    });
    if (!_second) _count();
  }

  void _count() {
    _clock?.cancel();
    _wait = 30;
    _clock = Timer.periodic(const Duration(seconds: 1), (clock) {
      if (--_wait <= 0) clock.cancel();
      setState(() {});
    });
  }

  @override
  void dispose() {
    _clock?.cancel();
    _code.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    if (_busy) return;
    setState(() => _busy = true);
    final api = ref.read(apiProvider), code = _code.text.trim();
    try {
      final answer = _second
          ? await api.post(_recovery ? '/auth/login/recovery-code' : '/auth/login/totp', {
              'mfa_token': widget.request.mfaToken,
              'code': code,
            })
          : await api.post('/auth/email-verification/confirm', {'challenge_id': _id, 'code': code});
      if (mounted) await takeAnswer(context, ref, answer);
    } on ApiError catch (e) {
      if (!mounted) return;
      HapticFeedback.mediumImpact();
      if (!_recovery) _code.clear();
      setState(
        () => _wrong = e.trouble == Trouble.offline ? troubleText(context, e) : context.t.wrongCode,
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _again() async {
    try {
      final answer = await ref.read(apiProvider).post('/auth/email-verification/resend', {
        'challenge_id': _id,
      });
      _id = answer['email_verification_id'] as String? ?? _id;
      _count();
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return PmPage(
      bar: const NavBar(),
      padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
      gap: 12,
      children: [
        Text(_second ? t.secondStep : t.checkMail, style: Ty.title.on(c.ink)),
        Text(
          _second
              ? (_recovery ? t.recoveryText : t.secondStepText)
              : t.checkMailText(widget.request.email),
          style: Ty.body.on(c.ink2),
        ),
        Shake(
          wrong: _wrong != null,
          child: Field(
            label: _recovery ? t.recoveryCode : t.code,
            controller: _code,
            autofocus: true,
            keyboard: _recovery ? TextInputType.text : TextInputType.number,
            autofill: const [AutofillHints.oneTimeCode],
            onDone: _send,
          ),
        ),
        Reveal(child: _wrong == null ? null : Text(_wrong!, style: Ty.sub.on(c.bad))),
        if (_second)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: TextAction(
              _recovery ? t.useApp : t.useRecovery,
              style: Ty.subM,
              onTap: () => setState(() {
                _recovery = !_recovery;
                _code.clear();
              }),
            ),
          )
        else
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: TextAction(
              _wait > 0 ? t.sendAgainIn(_wait) : t.sendAgain,
              style: Ty.subM,
              color: _wait > 0 ? c.ink3 : null,
              onTap: _wait > 0 ? null : _again,
            ),
          ),
        BigButton(t.goOn, busy: _busy, onTap: _code.text.trim().length >= 6 ? _send : null),
      ],
    );
  }
}

class ForgotPage extends ConsumerStatefulWidget {
  const ForgotPage({super.key, this.email = ''});

  final String email;

  @override
  ConsumerState<ForgotPage> createState() => _ForgotPageState();
}

class _ForgotPageState extends ConsumerState<ForgotPage> {
  late final _email = TextEditingController(text: widget.email)..addListener(() => setState(() {}));
  bool _busy = false, _sent = false;

  @override
  void dispose() {
    _email.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    setState(() => _busy = true);
    try {
      await ref.read(apiProvider).post('/auth/password-reset/request', {
        'email': _email.text.trim(),
      });
      if (mounted) setState(() => _sent = true);
    } on ApiError catch (e) {
      if (mounted) say(context, troubleText(context, e), bad: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    return PmPage(
      show: _sent,
      bar: const NavBar(),
      padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
      gap: 12,
      children: [
        Text(_sent ? t.checkMail : t.forgotTitle, style: Ty.title.on(c.ink)),
        Text(_sent ? t.resetSent(_email.text.trim()) : t.forgotText, style: Ty.body.on(c.ink2)),
        if (!_sent)
          Field(
            label: t.email,
            controller: _email,
            autofocus: true,
            keyboard: TextInputType.emailAddress,
            autofill: const [AutofillHints.email],
            onDone: _send,
          ),
        const SizedBox(height: 4),
        _sent
            ? BigButton(t.backToSignIn, onTap: () => context.pop())
            : BigButton(t.sendLink, busy: _busy, onTap: _email.text.contains('@') ? _send : null),
      ],
    );
  }
}
