import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/browser_sign_in.dart';
import '../../core/notes.dart';
import '../../core/push.dart';
import '../../core/session.dart';
import '../../core/settings.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'account_data.dart';
import 'account_page.dart';

/// Which events this person hears about in the app.
class Topics extends AsyncNotifier<Json> {
  @override
  Future<Json> build() => ref.watch(apiProvider).get('/notifications/preferences');

  bool on(String topic) =>
      ((state.value?['preferences'] as Json?)?[topic] as Json?)?['in_app'] != false;

  Future<void> set(String topic, bool on) async {
    final before = state.requireValue, all = {...before['preferences'] as Json};
    all[topic] = {
      ...all[topic] as Json? ?? const {'email_frequency': 'off'},
      'in_app': on,
    };
    state = AsyncData({...before, 'preferences': all});
    try {
      await ref.read(apiProvider).put('/notifications/preferences', {
        'digest_time': before['digest_time'],
        'digest_timezone': before['digest_timezone'],
        'preferences': all,
      });
    } on ApiError {
      state = AsyncData(before);
      rethrow;
    }
  }
}

final topicsProvider = AsyncNotifierProvider<Topics, Json>(Topics.new);

class SettingsPage extends ConsumerWidget {
  const SettingsPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final t = context.t,
        state = ref.watch(topicsProvider),
        topics = ref.read(topicsProvider.notifier);
    final settings = ref.watch(settingsProvider);
    return PmPage(
      bar: NavBar(title: t.settings),
      gap: 10,
      children: [
        _Head(t.tellMeWhen),
        const _PhoneSwitch(),
        if (!state.hasValue)
          state.hasError
              ? TroubleBox(state.error!, onRetry: () => ref.invalidate(topicsProvider))
              : const Skeleton([290])
        else
          RowCard(inset: 0, [
            PmRow(
              title: t.prefFailed,
              sub: t.prefFailedSub,
              end: PmSwitch(true, label: t.prefFailed, onChanged: null),
            ),
            for (final (topic, name) in [
              ('post_published', t.prefLive),
              ('new_engagement', t.prefComment),
              ('post_review', t.prefReview),
              ('account_needs_attention', t.prefSignedOut),
              ('free_slots', t.prefSlots),
            ])
              PmRow(
                title: name,
                sub: topic == 'free_slots' ? t.prefSlotsSub : null,
                end: PmSwitch(
                  topics.on(topic),
                  label: name,
                  onChanged: (on) async {
                    try {
                      await topics.set(topic, on);
                    } on ApiError catch (e) {
                      if (context.mounted) say(context, troubleText(context, e), bad: true);
                    }
                  },
                ),
              ),
          ]),
        const SizedBox(height: 10),
        _Head(t.appearance),
        Row(
          spacing: 12,
          children: [
            for (final (look, name) in [
              (ThemeMode.system, t.lookAuto),
              (ThemeMode.light, t.lookLight),
              (ThemeMode.dark, t.lookDark),
            ])
              Expanded(
                child: _Look(
                  look: look,
                  name: name,
                  on: settings.look == look,
                  onTap: () => ref.read(settingsProvider.notifier).setLook(look),
                ),
              ),
          ],
        ),
        const SizedBox(height: 10),
        RowCard([
          PmRow(
            icon: 'globe',
            title: t.language,
            value: settings.language == null
                ? t.languagePhone
                : _tongues[settings.language!.languageCode],
            chevron: true,
            onTap: () => _language(context, ref),
          ),
          PmRow(
            icon: 'trash-2',
            iconColor: context.c.bad,
            iconGround: context.c.badSoft,
            titleColor: context.c.bad,
            title: t.deleteAccount,
            onTap: () => context.push('/settings/delete'),
          ),
        ]),
      ],
    );
  }

  /// Each in its own words, so that it can be found from any language.
  static const _tongues = {'en': 'English', 'zh': '中文'};

  void _language(BuildContext context, WidgetRef ref) => showSheet<void>(context, (context) {
    final now = ref.read(settingsProvider).language?.languageCode;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(context.t.language),
        for (final (code, name) in [
          for (final e in _tongues.entries) (e.key, e.value),
          (null, context.t.languagePhone),
        ])
          PmRow(
            title: name,
            end: Tick(code == now),
            onTap: () {
              ref.read(settingsProvider.notifier).setLanguage(code == null ? null : Locale(code));
              Navigator.of(context).pop();
            },
          ),
      ],
    );
  });
}

/// Shown only while this phone keeps the notifications to itself.
class _PhoneSwitch extends ConsumerStatefulWidget {
  const _PhoneSwitch();

  @override
  ConsumerState<_PhoneSwitch> createState() => _PhoneSwitchState();
}

class _PhoneSwitchState extends ConsumerState<_PhoneSwitch> with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  /// The person may come back from the phone's settings.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) ref.invalidate(pushProvider);
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, push = ref.watch(pushProvider).value;
    if (push == null || !push.offered || push.allowed == Allowed.yes) {
      return const SizedBox.shrink();
    }
    final refused = push.allowed == Allowed.no;
    return PmCard(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
      child: PmRow(
        title: t.notesOff,
        sub: refused ? t.notesOffSub : null,
        end: SmallButton(
          refused ? t.openSettings : t.turnOn,
          kind: Kind.primary,
          onTap: refused
              ? Notes.plugin.openAppNotificationSettings
              : ref.read(pushProvider.notifier).ask,
        ),
      ),
    );
  }
}

class _Head extends StatelessWidget {
  const _Head(this.text);

  final String text;

  @override
  Widget build(BuildContext context) =>
      Semantics(header: true, child: Text(text, style: Ty.subS.on(context.c.ink2)));
}

/// A small screen in the colours it stands for.
class _Look extends StatelessWidget {
  const _Look({required this.look, required this.name, required this.on, required this.onTap});

  final ThemeMode look;
  final String name;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    final (ground, bar, plate) = switch (look) {
      ThemeMode.light => (Palette.light.card, Palette.light.ink, const Color(0xFFD8D6DD)),
      ThemeMode.dark => (const Color(0xFF17122B), const Color(0xFFFFFFFF), const Color(0xFF3A344C)),
      ThemeMode.system => (c.soft, c.brand, c.brand.withValues(alpha: .24)),
    };
    Widget line(double width, double height, Color color) => Container(
      width: width,
      height: height,
      decoration: BoxDecoration(
        color: color,
        borderRadius: BorderRadius.circular(height > 10 ? 6 : 4),
      ),
    );
    return Press(
      label: name,
      onTap: onTap,
      child: Column(
        spacing: 8,
        children: [
          AnimatedContainer(
            duration: Motion.tab,
            height: 84,
            width: double.infinity,
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(color: ground, borderRadius: BorderRadius.circular(Radii.m)),
            foregroundDecoration: BoxDecoration(
              borderRadius: BorderRadius.circular(Radii.m),
              border: Border.all(color: on ? c.brand : c.line, width: on ? 2.5 : 1),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 6,
              children: [line(40, 8, bar), line(64, 21, plate), line(64, 21, plate)],
            ),
          ),
          Text(name, style: Ty.subS.on(on ? c.brandText : c.ink2)),
        ],
      ),
    );
  }
}

final _lossProvider = FutureProvider.autoDispose<Json>(
  (ref) => ref.watch(apiProvider).get('/auth/account/deletion-impact'),
);

/// The ways this person signs in without a password, as (id, name).
final _waysProvider = FutureProvider.autoDispose<List<(String, String)>>((ref) async {
  final rows = await ref.watch(apiProvider).list('/auth/oidc/identities');
  return [
    for (final r in rows)
      if (r['active'] == true) (r['provider_id'] as String, r['provider_name'] as String),
  ];
});

/// Says what goes and asks who is there; the stores ask for this way out inside the app.
class DeleteAccountPage extends ConsumerStatefulWidget {
  const DeleteAccountPage({super.key});

  @override
  ConsumerState<DeleteAccountPage> createState() => _DeleteAccountPageState();
}

class _DeleteAccountPageState extends ConsumerState<DeleteAccountPage> {
  final _password = TextEditingController();
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _password.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _password.dispose();
    super.dispose();
  }

  Future<void> _delete({String? through}) async {
    final t = context.t, api = ref.read(apiProvider), me = await ref.read(meProvider.future);
    setState(() => _busy = true);
    try {
      String? grant;
      if (through != null) {
        final proof = await browserSignIn(api, through, action: 'account.delete');
        if (proof == null || !mounted) return;
        grant = proof['reauth_grant'] as String;
        if (!await confirm(
          context,
          title: t.deleteAccountTitle,
          text: t.deleteAccountKeeps,
          yes: t.deleteAccountForever,
        )) {
          return;
        }
      }
      await api.delete('/auth/account', null, {
        'confirm_email': me.email,
        'current_password': through == null ? _password.text : '',
        'reauth_grant': ?grant,
      });
      await ref.read(sessionProvider.notifier).drop();
    } on ApiError catch (e) {
      if (!mounted) return;
      say(
        context,
        e.status == 401 && through == null ? t.passwordNotRight : troubleText(context, e),
        bad: true,
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t;
    final me = ref.watch(meProvider).value, loss = ref.watch(_lossProvider);
    final ways = ref.watch(_waysProvider).value ?? const [];
    final store = ref.watch(planProvider).value?.store;
    final what = loss.value, blocked = (what?['blockers'] as List? ?? const []).cast<Json>();
    final ready = what != null && me != null && blocked.isEmpty;
    return PmPage(
      bar: NavBar(title: t.deleteAccount),
      foot: !ready
          ? null
          : me.hasPassword
          ? BigButton(
              t.deleteAccountForever,
              kind: Kind.danger,
              busy: _busy,
              onTap: _password.text.isEmpty ? null : _delete,
            )
          : Column(
              mainAxisSize: MainAxisSize.min,
              spacing: 10,
              children: [
                for (final (id, name) in ways)
                  BigButton(
                    t.continueWith(name),
                    kind: Kind.danger,
                    busy: _busy,
                    onTap: () => _delete(through: id),
                  ),
              ],
            ),
      children: [
        const SizedBox(height: 4),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: IconTile('trash-2', size: 60, color: c.bad, ground: c.badSoft),
        ),
        Text(t.deleteAccountTitle, style: Ty.large.on(c.ink)),
        if (what == null)
          loss.hasError
              ? TroubleBox(loss.error!, onRetry: () => ref.invalidate(_lossProvider))
              : const Skeleton([48, 62])
        else ...[
          Text(
            t.deleteAccountText(
              what['publications'] as int? ?? 0,
              what['social_accounts'] as int? ?? 0,
            ),
            style: Ty.body.on(c.ink2),
          ),
          Hint('globe', t.deleteAccountKeeps),
          if (store == 'app_store' || store == 'google_play')
            Hint(
              'credit-card',
              t.deleteAccountStore(store == 'app_store' ? 'App Store' : 'Google Play'),
            ),
          for (final b in blocked)
            PmCard(
              color: c.warnSoft,
              child: Text(b['message'] as String? ?? '', style: Ty.sub.on(c.warn)),
            ),
          if (ready && me.hasPassword)
            Field(label: t.deleteAccountPassword, controller: _password, secret: true)
          else if (ready && ways.isNotEmpty)
            Hint('shield-check', t.deleteAccountAgain(ways.first.$2)),
        ],
      ],
    );
  }
}
