import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'account_data.dart';

/// Takes one network's sign-in to its end. Gives the connected channels, or null when the person
/// left; what went wrong is said on the spot.
Future<List<String>?> connectNetwork(BuildContext context, WidgetRef ref, Network network) async {
  switch (network.platform) {
    case 'telegram':
      return showSheet<List<String>>(context, (_) => const _Telegram());
    case 'instagram' when network.modes.length > 1:
      final mode = await _instagramWay(context);
      if (mode == null || !context.mounted) return null;
      return _throughBrowser(context, ref, network, mode: mode);
    case 'instagram' when network.modes.length == 1:
      return _throughBrowser(context, ref, network, mode: network.modes.single);
    case 'mastodon' || 'pixelfed':
      return _form(context, network);
  }
  return network.way == 'oauth' ? _throughBrowser(context, ref, network) : _form(context, network);
}

Future<List<String>?> _form(BuildContext context, Network network) =>
    showSheet<List<String>>(context, (_) => _Form(network));

Future<String?> _instagramWay(BuildContext context) => showSheet<String>(
  context,
  (context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      SheetTitle(context.t.instagramHow),
      PmRow(
        lead: const NetworkMark('instagram', size: 38),
        title: context.t.instagramDirect,
        sub: context.t.instagramDirectSub,
        onTap: () => Navigator.of(context).pop('instagram_login'),
      ),
      PmRow(
        lead: const NetworkMark('facebook', size: 38),
        title: context.t.instagramPage,
        sub: context.t.instagramPageSub,
        onTap: () => Navigator.of(context).pop('oauth'),
      ),
    ],
  ),
);

/// The network's own page in the browser. It returns to the app, and the app finishes with its own
/// session: whoever else catches the way back can do nothing with it.
Future<List<String>?> _throughBrowser(
  BuildContext context,
  WidgetRef ref,
  Network network, {
  String? mode,
  String? server,
}) async {
  final api = ref.read(apiProvider), t = context.t, name = networkName(network.platform);
  void sorry(String text) {
    if (context.mounted) say(context, text, bad: true);
  }

  try {
    final workspace = await ref.read(workspaceProvider.future);
    final start = await api.get('/accounts/${network.platform}/auth-url', {
      'workspace_id': workspace.id,
      'connection_mode': mode,
      'instance_url': server,
      'app': true,
    });
    final back = await FlutterWebAuth2.authenticate(
      url: start['url'] as String,
      callbackUrlScheme: 'postmovo',
    );
    final answer = await api.post('/accounts/${network.platform}/app-callback', {
      'query': Uri.parse(back).query,
    });
    switch (answer['status']) {
      case 'connected':
        return (answer['account_ids'] as List).cast<String>();
      case 'choose' when context.mounted:
        return await showSheet<List<String>>(
          context,
          (_) => _Choose(answer['connection_id'] as String),
        );
      case 'failed':
        sorry(switch (answer['reason']) {
          'account_save_failed' => t.connectNotSaved,
          'facebook_no_pages' => t.connectNoPages(name),
          'instagram_no_page_linked_account' => t.connectInstagramPage,
          _ => t.connectFailed(name),
        });
    }
  } on PlatformException {
    // The page was closed.
  } on ApiError catch (e) {
    if (context.mounted) sorry(troubleText(context, e));
  }
  return null;
}

/// One sign-in can open several pages or channels; here one says which.
class _Choose extends ConsumerStatefulWidget {
  const _Choose(this.id);

  final String id;

  @override
  ConsumerState<_Choose> createState() => _ChooseState();
}

class _ChooseState extends ConsumerState<_Choose> {
  final _chosen = <String>{};
  List<Json>? _options;
  Object? _trouble;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _trouble = null);
    try {
      final answer = await ref.read(apiProvider).get('/accounts/selections/${widget.id}');
      if (!mounted) return;
      setState(() {
        _options = (answer['options'] as List? ?? const []).cast<Json>();
        if (_options!.length == 1) _chosen.add(_options!.single['id'] as String);
      });
    } on ApiError catch (e) {
      if (mounted) setState(() => _trouble = e);
    }
  }

  Future<void> _save() async {
    setState(() => _busy = true);
    try {
      final answer = await ref.read(apiProvider).post(
        '/accounts/selections/${widget.id}/complete',
        {'selection_ids': _chosen.toList()},
      );
      if (mounted) Navigator.of(context).pop((answer['account_ids'] as List).cast<String>());
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _trouble = e;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, options = _options;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(t.chooseAccounts),
        if (options == null)
          _trouble == null ? const Skeleton([56, 56]) : TroubleBox(_trouble!, onRetry: _load)
        else ...[
          for (final o in options)
            () {
              final id = o['id'] as String, name = _first([o['display_name'], o['username'], id]);
              return PmRow(
                lead: Avatar(url: o['avatar_url'] as String? ?? '', name: name, size: 42),
                title: name,
                sub: _first([o['description'], if (o['username'] != name) o['username'], '']),
                end: Tick(_chosen.contains(id)),
                onTap: () =>
                    setState(() => _chosen.contains(id) ? _chosen.remove(id) : _chosen.add(id)),
              );
            }(),
          if (_trouble != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(troubleText(context, _trouble!), style: Ty.sub.on(context.c.bad)),
            ),
          const SizedBox(height: 14),
          BigButton(
            t.connectChosen(_chosen.length),
            busy: _busy,
            onTap: _chosen.isEmpty ? null : _save,
          ),
        ],
      ],
    );
  }

  static String _first(List<Object?> from) =>
      from.whereType<String>().firstWhere((s) => s.isNotEmpty, orElse: () => '');
}

/// Networks that are opened with a key or a password instead of a page of their own.
class _Form extends ConsumerStatefulWidget {
  const _Form(this.network);

  final Network network;

  @override
  ConsumerState<_Form> createState() => _FormState();
}

class _FormState extends ConsumerState<_Form> {
  late final List<(String, String)> _fields = switch (widget.network.platform) {
    'bluesky' => [('handle', 'text'), ('app_password', 'password')],
    'discord' => [('webhook_url', 'url')],
    'mastodon' || 'pixelfed' => [('instance_url', 'url')],
    'lemmy' ||
    'piefed' ||
    'peertube' => [('instance_url', 'url'), ('username', 'text'), ('password', 'password')],
    _ => widget.network.fields,
  };
  late final _text = {
    for (final (key, _) in _fields) key: TextEditingController()..addListener(_typed),
  };
  bool _busy = false;
  String? _wrong;

  String get _platform => widget.network.platform;
  bool get _ready => _text.values.every((v) => v.text.trim().isNotEmpty);

  void _typed() => setState(() => _wrong = null);

  @override
  void dispose() {
    for (final field in _text.values) {
      field.dispose();
    }
    super.dispose();
  }

  String _name(String key) => switch (key) {
    'handle' => context.t.fieldHandle,
    'app_password' || 'application_password' => context.t.fieldAppPassword,
    'webhook_url' => context.t.fieldWebhook,
    'instance_url' => context.t.serverAddress,
    'site_url' => context.t.fieldSite,
    'username' => context.t.fieldUser,
    'password' => context.t.password,
    'access_token' => context.t.fieldToken,
    'private_key' => context.t.fieldPrivateKey,
    _ => context.t.fieldApiKey,
  };

  String get _example => switch (_platform) {
    'bluesky' => 'name.bsky.social',
    'mastodon' => 'mastodon.social',
    'pixelfed' => 'pixelfed.social',
    'lemmy' => 'lemmy.world',
    'piefed' => 'piefed.social',
    'peertube' => 'video.example.org',
    'discord' => 'discord.com/api/webhooks/…',
    _ => '',
  };

  String? get _hint => switch (_platform) {
    'bluesky' => context.t.hintBluesky,
    'discord' => context.t.hintDiscord,
    'wordpress' => context.t.hintWordpress,
    'devto' => context.t.hintDevto,
    'hashnode' => context.t.hintHashnode,
    _ => null,
  };

  static String _address(String text) {
    final clean = text.trim();
    return clean.startsWith('http') ? clean : 'https://$clean';
  }

  Future<void> _send() async {
    if (!_ready || _busy) return;
    final values = {
      for (final (key, kind) in _fields)
        key: kind == 'url' ? _address(_text[key]!.text) : _text[key]!.text.trim(),
    };
    if (const {'mastodon', 'pixelfed'}.contains(_platform)) {
      return _browse(server: values['instance_url']);
    }
    setState(() => _busy = true);
    try {
      final workspace = await ref.read(workspaceProvider.future);
      final own = const {'bluesky', 'lemmy', 'piefed', 'peertube'}.contains(_platform);
      final answer = await ref.read(apiProvider).post(
        own
            ? '/accounts/$_platform/login'
            : _platform == 'discord'
            ? '/accounts/discord/webhook'
            : '/accounts/credentials',
        {
          'workspace_id': workspace.id,
          if (own || _platform == 'discord')
            ...values
          else ...{
            'platform': _platform,
            'values': values,
          },
        },
      );
      if (!mounted) return;
      var ids = (answer['account_ids'] as List? ?? const []).cast<String>();
      if (answer['selection_required'] == true) {
        final chosen = await showSheet<List<String>>(
          context,
          (_) => _Choose(answer['connection_id'] as String),
        );
        if (chosen == null || !mounted) return setState(() => _busy = false);
        ids = chosen;
      }
      Navigator.of(context).pop(ids);
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _wrong = troubleText(context, e);
      });
    }
  }

  Future<void> _browse({String? server}) async {
    setState(() => _busy = true);
    final ids = await _throughBrowser(context, ref, widget.network, server: server);
    if (!mounted) return;
    ids == null ? setState(() => _busy = false) : Navigator.of(context).pop(ids);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c,
        t = context.t,
        secret = _fields.any((f) => f.$2 == 'password') || _platform == 'discord';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: risen([
        SheetTitle(
          t.connectTo(networkName(_platform)),
          sub: _hint,
          end: Padding(
            padding: const EdgeInsetsDirectional.only(start: 12),
            child: NetworkMark(_platform, size: 38),
          ),
        ),
        for (final (i, (key, kind)) in _fields.indexed) ...[
          Field(
            label: _name(key),
            controller: _text[key]!,
            secret: kind == 'password',
            hint: i == 0 ? _example : null,
            keyboard: kind == 'url' ? TextInputType.url : null,
            autofocus: i == 0,
            next: i < _fields.length - 1,
            onDone: i < _fields.length - 1 ? null : _send,
          ),
          const SizedBox(height: 10),
        ],
        Reveal(
          child: _wrong == null
              ? null
              : Padding(
                  padding: const EdgeInsets.fromLTRB(4, 0, 4, 10),
                  child: Text(_wrong!, style: Ty.sub.on(c.bad)),
                ),
        ),
        Shake(
          wrong: _wrong != null && !_busy,
          child: BigButton(t.connect, busy: _busy, onTap: _ready ? _send : null),
        ),
        if (_platform == 'discord' && widget.network.modes.contains('bot'))
          BigButton(t.discordBot, kind: Kind.ghost, onTap: _busy ? null : _browse),
        if (secret)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              spacing: 6,
              children: [
                PmIcon('lock', size: 13, color: c.ink3),
                Text(t.hintKept, style: Ty.cap.on(c.ink3)),
              ],
            ),
          ),
      ]),
    );
  }
}

/// Telegram has no sign-in page: its bot is added to the channel and told a one-time command.
class _Telegram extends ConsumerStatefulWidget {
  const _Telegram();

  @override
  ConsumerState<_Telegram> createState() => _TelegramState();
}

class _TelegramState extends ConsumerState<_Telegram> {
  Json? _command;
  Object? _trouble;
  String? _refused;
  Timer? _again;

  @override
  void initState() {
    super.initState();
    _ask();
  }

  @override
  void dispose() {
    _again?.cancel();
    super.dispose();
  }

  Future<void> _ask() async {
    setState(() => _command = _trouble = _refused = null);
    try {
      final workspace = await ref.read(workspaceProvider.future);
      final answer = await ref.read(apiProvider).post('/accounts/telegram/connection-code', {
        'workspace_id': workspace.id,
      });
      if (!mounted) return;
      setState(() => _command = answer);
      _watch();
    } on ApiError catch (e) {
      if (mounted) setState(() => _trouble = e);
    }
  }

  void _watch() => _again = Timer(const Duration(seconds: 3), () async {
    try {
      final now = await ref
          .read(apiProvider)
          .get('/accounts/telegram/connection-code/${_command!['id']}');
      if (!mounted) return;
      if (now['state'] == 'connected') return Navigator.of(context).pop(const <String>[]);
      if (now['state'] == 'failed') {
        return setState(() => _refused = now['reason'] as String? ?? 'other');
      }
    } on ApiError {
      // The next look may get through.
    }
    if (mounted) _watch();
  });

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, command = _command;
    if (_trouble != null) return TroubleBox(_trouble!, onRetry: _ask);
    if (command == null) return const Skeleton([60, 54, 60, 54]);
    final bot = command['bot_username'] as String, code = command['code'] as String;
    void add(String how) =>
        launchUrl(Uri.parse('https://t.me/$bot?$how'), mode: LaunchMode.externalApplication);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: risen([
        SheetTitle(t.connectTo('Telegram'), end: const NetworkMark('telegram', size: 38)),
        Text(t.telegramAdd('@$bot'), style: Ty.bodyM.on(c.ink)),
        const SizedBox(height: 10),
        Row(
          spacing: 10,
          children: [
            Expanded(
              child: BigButton(
                t.telegramChannel,
                kind: Kind.soft,
                onTap: () => add('startchannel&admin=post_messages+edit_messages+delete_messages'),
              ),
            ),
            Expanded(
              child: BigButton(
                t.telegramGroup,
                kind: Kind.soft,
                onTap: () => add('startgroup&admin=delete_messages'),
              ),
            ),
          ],
        ),
        const SizedBox(height: 20),
        Text(t.telegramPost, style: Ty.bodyM.on(c.ink)),
        const SizedBox(height: 10),
        Container(
          padding: const EdgeInsetsDirectional.fromSTEB(16, 6, 8, 6),
          decoration: BoxDecoration(color: c.fill, borderRadius: BorderRadius.circular(Radii.m)),
          child: Row(
            children: [
              Expanded(child: SelectableText(code, style: Ty.bodyM.on(c.ink))),
              SmallButton(
                t.copy,
                kind: Kind.white,
                onTap: () {
                  Clipboard.setData(ClipboardData(text: code));
                  HapticFeedback.selectionClick();
                },
              ),
            ],
          ),
        ),
        const SizedBox(height: 16),
        if (_refused == null)
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            spacing: 10,
            children: [
              SizedBox.square(
                dimension: 16,
                child: CircularProgressIndicator(strokeWidth: 2, color: c.brand),
              ),
              Text(t.telegramWait, style: Ty.sub.on(c.ink3)),
            ],
          )
        else ...[
          Text(switch (_refused) {
            'bot_not_admin' || 'bot_cannot_post' => t.telegramRights,
            'connected_elsewhere' => t.telegramTaken,
            _ => t.connectFailed('Telegram'),
          }, style: Ty.sub.on(c.bad)),
          const SizedBox(height: 10),
          BigButton(t.tryAgain, onTap: _ask),
        ],
      ]),
    );
  }
}
