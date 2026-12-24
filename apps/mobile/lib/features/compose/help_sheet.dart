import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'composer.dart';

/// Whether this server has a model to write with.
final writingHelpProvider = FutureProvider<bool>((ref) async {
  try {
    final answer = await ref.watch(apiProvider).get('/publication-builds/config');
    return answer['available'] == true;
  } on ApiError {
    return false;
  }
});

/// Suggests other words for [text]. Gives back what the person took: one text under "text", or one
/// for each channel under its id. Null when nothing is to change.
Future<Map<String, String>?> showHelp(
  BuildContext context, {
  required Composer post,
  required String text,
  required List<Channel> channels,
  required bool fit,
}) => showSheet<Map<String, String>>(
  context,
  (_) => _HelpSheet(post: post, text: text, channels: channels, fit: fit),
);

const _languages = {
  'en': 'English',
  'zh-Hant': '繁體中文',
  'zh-Hans': '简体中文',
  'ja': '日本語',
  'ko': '한국어',
  'es': 'Español',
  'pt-BR': 'Português',
  'fr': 'Français',
  'de': 'Deutsch',
  'it': 'Italiano',
  'id': 'Bahasa Indonesia',
  'th': 'ไทย',
  'vi': 'Tiếng Việt',
  'ar': 'العربية',
};

class _HelpSheet extends ConsumerStatefulWidget {
  const _HelpSheet({
    required this.post,
    required this.text,
    required this.channels,
    required this.fit,
  });

  final Composer post;
  final String text;

  /// The channels that would show the text.
  final List<Channel> channels;

  /// Whether every channel can have a text of its own.
  final bool fit;

  @override
  ConsumerState<_HelpSheet> createState() => _HelpSheetState();
}

class _HelpSheetState extends ConsumerState<_HelpSheet> {
  String? _task, _language;
  Map<String, String> _found = const {};
  final _earlier = <String>[];
  ApiError? _error;
  bool _busy = false;
  int _asked = 0;

  int? _limit(Channel ch) => textLimit(widget.post, ch);

  List<Json> get _targets {
    if (_task == 'fit') {
      return [
        for (final ch in widget.channels)
          {'id': ch.id, 'platform': ch.platform, 'max_characters': ?_limit(ch)},
      ];
    }
    // The tightest channel sets the length, unless the text was meant to be longer anyway.
    Channel? tight;
    var least = 1 << 30;
    for (final ch in widget.channels) {
      final limit = _limit(ch);
      if (limit == null) continue;
      final left = limit - textLength(ch.platform, widget.text);
      if (left < least) (tight, least) = (ch, left);
    }
    return [
      {
        'id': 'text',
        if (tight != null) 'platform': tight.platform,
        if (tight != null && (least >= 0 || _task == 'shorter')) 'max_characters': _limit(tight),
      },
    ];
  }

  void _start(String task) {
    setState(() {
      _task = task;
      _found = const {};
      _earlier.clear();
      _error = null;
      _busy = false;
      _asked++;
    });
    if (task != 'translate' || _language != null) _ask();
  }

  Future<void> _ask() async {
    final mark = ++_asked;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final answer = await ref.read(apiProvider).post('/post-builder/app-writing', {
        'workspace_id': widget.post.workspaceId,
        'task': _task,
        'text': widget.text,
        if (_task == 'translate') 'language': _language,
        'targets': _targets,
        if (_earlier.isNotEmpty) 'earlier': _earlier.reversed.take(3).toList(),
      });
      if (!mounted || mark != _asked) return;
      setState(() {
        _busy = false;
        _found = {
          for (final s in (answer['suggestions'] as List).cast<Json>())
            s['id'] as String: s['text'] as String,
        };
        if (_task != 'fit') _earlier.addAll(_found.values);
      });
    } on ApiError catch (e) {
      if (!mounted || mark != _asked) return;
      setState(() {
        _busy = false;
        _error = e;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, c = context.c;
    final one = widget.channels.length == 1 ? widget.channels.first : null;
    final tasks = {
      'shorter': t.helpShorter,
      'warmer': t.helpWarmer,
      'hook': t.helpHook,
      'spelling': t.helpSpelling,
      if (one != null)
        'fit': t.helpFitOne(networkName(one.platform))
      else if (widget.fit && widget.channels.length > 1)
        'fit': t.helpFit,
      'translate': t.helpTranslate,
    };
    final same = _found.length == 1 && _found.values.first.trim() == widget.text.trim();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: risen([
        SheetTitle(t.helpTitle),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final MapEntry(:key, :value) in tasks.entries)
              PmChip(value, ground: c.fill, on: _task == key, onTap: () => _start(key)),
          ],
        ),
        Reveal(
          child: _task != 'translate'
              ? null
              : Container(
                  height: 52,
                  padding: const EdgeInsets.only(top: 14),
                  child: ListView(
                    scrollDirection: Axis.horizontal,
                    children: [
                      for (final MapEntry(:key, :value) in _languages.entries)
                        Padding(
                          padding: const EdgeInsetsDirectional.only(end: 8),
                          child: PmChip(
                            value,
                            ground: c.fill,
                            on: _language == key,
                            onTap: () {
                              _language = key;
                              _start('translate');
                            },
                          ),
                        ),
                    ],
                  ),
                ),
        ),
        const SizedBox(height: 16),
        AnimatedSize(
          duration: context.calm
              ? const Duration(milliseconds: 1)
              : const Duration(milliseconds: 320),
          curve: Motion.glide,
          alignment: Alignment.topCenter,
          child: _error != null
              ? _Card(
                  child: Text(switch (_error!.status) {
                    429 => t.helpFull,
                    502 || 503 => t.helpAway,
                    _ => troubleText(context, _error!),
                  }, style: Ty.body.on(c.bad)),
                )
              : _busy
              ? const Skeleton([96])
              : _found.isEmpty
              ? const SizedBox(width: double.infinity)
              : Column(
                  spacing: 10,
                  children: [
                    for (final (i, MapEntry(:key, :value)) in _found.entries.indexed)
                      Rise(
                        key: ValueKey(value),
                        order: i,
                        child: _Card(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            spacing: 8,
                            children: [
                              if (_task == 'fit' && one == null)
                                if (widget.channels.where((ch) => ch.id == key).firstOrNull
                                    case final ch?)
                                  Row(
                                    spacing: 8,
                                    children: [
                                      NetworkMark(ch.platform, size: 20),
                                      Text(networkName(ch.platform), style: Ty.subS.on(c.ink)),
                                    ],
                                  ),
                              SelectableText(value, style: Ty.body.on(c.ink)),
                              Text(
                                same
                                    ? t.helpSame
                                    : t.helpLength(value.runes.length, widget.text.runes.length),
                                style: Ty.cap.on(c.brandText),
                              ),
                            ],
                          ),
                        ),
                      ),
                  ],
                ),
        ),
        Reveal(
          child: _found.isEmpty && _error == null
              ? null
              : Padding(
                  padding: const EdgeInsets.only(top: 14),
                  child: Row(
                    spacing: 10,
                    children: [
                      Expanded(
                        child: BigButton(t.tryAgain, kind: Kind.plain, onTap: _busy ? null : _ask),
                      ),
                      if (_error == null)
                        Expanded(
                          child: BigButton(
                            t.helpUse,
                            onTap: _busy || same ? null : () => Navigator.of(context).pop(_found),
                          ),
                        ),
                    ],
                  ),
                ),
        ),
        const SizedBox(height: 12),
        Text(t.helpNote, textAlign: TextAlign.center, style: Ty.cap.on(c.ink3)),
      ]),
    );
  }
}

class _Card extends StatelessWidget {
  const _Card({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) => Container(
    width: double.infinity,
    padding: const EdgeInsets.all(16),
    decoration: BoxDecoration(color: context.c.soft, borderRadius: BorderRadius.circular(Radii.l)),
    child: child,
  );
}
