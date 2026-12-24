import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api.dart';
import '../../core/words.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../reminders/who_sheet.dart';
import 'compose_page.dart';
import 'composer.dart';
import 'time_sheet.dart';

/// Format and settings of one channel, as the server describes them. The app knows no network by
/// name here: a new setting on the server shows up without a new app.
class ChannelSettings extends ConsumerWidget {
  const ChannelSettings({super.key, required this.post, required this.channel});

  final Composer post;
  final Channel channel;

  static const _simple = {'boolean', 'select', 'text', 'textarea', 'url', 'tags', 'number'};

  /// These need the big screen: polls, chains of replies, people in a picture.
  static const _big = {
    'poll',
    'follow_up',
    'media_picker',
    'user_picker',
    'captions_file', //
    'structured_editor', 'media_tags', 'text_card', 'gif_picker', 'focal_point', 'alt_text',
  };

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final fit = post.fits[channel.id], t = context.t;
    if (fit == null) {
      return channel.signedOut
          ? PmCard(
              child: Row(
                spacing: 12,
                children: [
                  Expanded(
                    child: Text(
                      t.signedOutBy(networkName(channel.platform)),
                      style: Ty.sub.on(context.c.bad),
                    ),
                  ),
                  SmallButton(
                    t.signIn,
                    kind: Kind.primary,
                    onTap: () => context.push('/channels/${channel.id}/sign-in'),
                  ),
                ],
              ),
            )
          : const SizedBox();
    }
    final names =
        ref.watch(wordsProvider(Localizations.localeOf(context).languageCode)).value ??
        const Words({}, []);
    final version = post.version(channel.id), values = version.settings, formats = fit.formats;
    final now = formats.indexWhere((f) => f['output_profile'] == fit.format);
    final rows = <Widget>[], waiting = <String>[];
    final all = [for (final p in post.parts) ...p.media],
        film = all.where((m) => m.isVideo).firstOrNull;
    var covered = false;
    for (final s in fit.settings) {
      if (!applies(s, fit, values)) continue;
      final name = names(s['label'] as String? ?? ''), key = s['key'] as String;
      if (s['control'] == 'cover_frame' || (coverPictures.contains(key) && film != null)) {
        if (film == null || covered) continue;
        covered = true;
        final needed = s['required'] == true && values[key] == null;
        rows.add(
          PmRow(
            title: t.cover,
            value: needed
                ? t.choose
                : film.photo != null || film.coverAt != null || values[key] != null
                ? t.coverChosen
                : t.coverByItself,
            titleColor: needed ? context.c.warn : null,
            onTap: () => openFilm(context, post, film, [channel]),
          ),
        );
        continue;
      }
      if (s['control'] == 'cover_index') {
        if (film != null || all.length < 2) continue;
        final now = (values[key] as num? ?? 0).toInt().clamp(0, all.length - 1);
        rows.add(
          PmRow(
            title: name,
            end: AttachmentCover(all[now], size: 40, radius: 10),
            onTap: () => _chooseCover(context, name, all, now, (i) {
              values[key] = i;
              post.touch();
            }),
          ),
        );
        continue;
      }
      if (!_simple.contains(s['type']) || _big.contains(s['control'])) {
        if (s['required'] == true) waiting.add(name);
        continue;
      }
      rows.add(
        _Setting(post: post, channel: channel, fit: fit, definition: s, name: name, names: names),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 14,
      children: [
        if (formats.length > 1)
          Segments(
            [for (final f in formats) _short(names(f['label'] as String? ?? ''))],
            index: now < 0 ? 0 : now,
            onChanged: (i) {
              version.format = formats[i]['output_profile'] as String;
              post.touch();
            },
          ),
        RowCard(inset: 0, [
          PmRow(
            title: t.whoPosts,
            value: version.byPerson ? t.iPostShort : t.autoPostsShort,
            onTap: () => _who(context, ref),
          ),
          ...rows,
        ]),
        if (waiting.isNotEmpty)
          Text(t.finishOnComputer(waiting.join(', ')), style: Ty.sub.on(context.c.warn)),
      ],
    );
  }

  void _chooseCover(
    BuildContext context,
    String title,
    List<Attachment> all,
    int now,
    ValueChanged<int> onPick,
  ) => showSheet<void>(
    context,
    (sheet) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(title),
        Wrap(
          spacing: 10,
          runSpacing: 10,
          children: [
            for (final (i, m) in all.indexed)
              Semantics(
                selected: i == now,
                child: Press(
                  onTap: () {
                    onPick(i);
                    Navigator.of(sheet).pop();
                  },
                  child: Container(
                    padding: const EdgeInsets.all(3),
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(18),
                      border: Border.all(
                        color: i == now ? context.c.brand : context.c.raised,
                        width: 3,
                      ),
                    ),
                    child: AttachmentCover(m, size: 88, radius: 13),
                  ),
                ),
              ),
          ],
        ),
      ],
    ),
  );
  Future<void> _who(BuildContext context, WidgetRef ref) async {
    final version = post.version(channel.id), at = post.at;
    final mine = await askWhoPosts(
      context,
      channel: channel,
      byPerson: version.byPerson,
      // The time the bar below shows.
      at: at != null && at.isAfter(DateTime.now())
          ? at
          : ref.read(nextSlotsProvider(post.channels.join(','))).firstOrNull,
      others: [
        for (final id in post.channels)
          if (id != channel.id && !post.version(id).byPerson) ?post.fits[id]?.platform,
      ],
    );
    if (mine == null || mine == version.byPerson) return;
    version.byPerson = mine;
    post.touch();
  }

  /// "Instagram Reel" beside its two brothers is just "Reel".
  String _short(String label) {
    final own = networkName(channel.platform),
        rest = label.startsWith(own) ? label.substring(own.length).trim() : label;
    return rest.isEmpty ? label : rest[0].toUpperCase() + rest.substring(1);
  }

  static bool applies(Json s, Fit fit, Json values) {
    if (s['scope'] != 'destination') return false;
    // The look of a text card is a job for the big screen; the phone keeps light or dark.
    final key = s['key'] as String;
    if (key.startsWith('text_card') && key != 'text_card_appearance') return false;
    if (s['legacy'] == true && values[s['key']] == null) return false;
    if ((s['unavailable_reason'] as String? ?? '').isNotEmpty) return false;
    final profiles = s['output_profiles'] as List?;
    if (profiles != null && profiles.isNotEmpty && !profiles.contains(fit.format)) return false;
    return (s['dependencies'] as List? ?? const []).cast<Json>().every(
      (d) => meets(d, fit, values),
    );
  }

  static Object? valueOf(String key, Fit fit, Json values) => values.containsKey(key)
      ? values[key]
      : fit.settings.where((s) => s['key'] == key).firstOrNull?['default'];

  static bool meets(Json rule, Fit fit, Json values) {
    final now = valueOf(rule['key'] as String, fit, values), want = rule['value'];
    final there = now != null && now != '' && now != false && !(now is List && now.isEmpty);
    return switch (rule['operator']) {
      'equals' => (now ?? false) == want,
      'not_equals' => now != want,
      'present' => there,
      'absent' => !there,
      'in' => want is List && want.contains(now),
      _ => true,
    };
  }
}

class _Setting extends ConsumerWidget {
  const _Setting({
    required this.post,
    required this.channel,
    required this.fit,
    required this.definition,
    required this.name,
    required this.names,
  });

  final Composer post;
  final Channel channel;
  final Fit fit;
  final Json definition;
  final String name;
  final Words names;

  String get _key => definition['key'] as String;

  void _set(Object? value) {
    final values = post.version(channel.id).settings;
    value == null || value == '' ? values.remove(_key) : values[_key] = value;
    post.touch();
  }

  List<Json> get _choices {
    final given = (definition['options'] as List? ?? const []).cast<String>();
    if (given.isNotEmpty) {
      return [
        for (final v in given) {'value': v, 'label': names.choice(_key, v)},
      ];
    }
    return [
      for (final o
          in fit.options[_key] ?? fit.options[definition['options_source']] ?? const <Json>[])
        {'value': o['value'], 'label': _own(o['label'] as String? ?? '${o['value']}')},
    ];
  }

  /// Lists the network makes for everyone are put into the reader's words; names people chose stay.
  String _own(String label) =>
      const {
        'tiktok_privacy_levels',
        'youtube_categories',
        'peertube_licences',
      }.contains(definition['options_source'])
      ? names(label)
      : label;

  bool _shut(Object? value, Json values) =>
      (definition['option_rules'] as List? ?? const []).cast<Json>().any(
        (r) =>
            (r['value'] == value || (r['values'] as List? ?? const []).contains(value)) &&
            (r['disabled_when'] as List? ?? r['when'] as List? ?? const []).cast<Json>().any(
              (rule) => ChannelSettings.meets(rule, fit, values),
            ),
      );

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context.c, t = context.t, values = post.version(channel.id).settings;
    final value = ChannelSettings.valueOf(_key, fit, values), type = definition['type'];
    final needed = definition['required'] == true && (value == null || value == '');
    if (type == 'boolean') {
      final shut =
          value != true &&
          (definition['disabled_when'] as List? ?? const []).cast<Json>().any(
            (r) => ChannelSettings.meets(r, fit, values),
          );
      return PmRow(
        title: name,
        sub: shut ? names(definition['disabled_reason'] as String? ?? '') : null,
        end: PmSwitch(value == true, label: name, onChanged: shut ? null : _set),
      );
    }
    final shown = switch (type) {
      'select' =>
        _choices.where((o) => o['value'] == value).firstOrNull?['label'] as String? ??
            values['${_key}_label'] as String? ??
            (value is String && value.isNotEmpty ? names.choice(_key, value) : null),
      'tags' => value is List ? value.join(', ') : value as String?,
      _ => value?.toString(),
    };
    final empty = shown == null || shown.isEmpty;
    return PmRow(
      title: name,
      value: empty ? (needed ? t.choose : t.none) : shown.replaceAll('\n', ' '),
      titleColor: needed ? c.warn : null,
      onTap: () => type == 'select' ? _choose(context) : _write(context, value),
    );
  }

  void _choose(BuildContext context) => showSheet<void>(
    context,
    scroll: false,
    (sheet) => _Choices(
      title: name,
      given: _choices,
      source: definition['options_source'] as String?,
      channelId: channel.id,
      now: ChannelSettings.valueOf(_key, fit, post.version(channel.id).settings),
      shut: (v) => _shut(v, post.version(channel.id).settings),
      needed: definition['required'] == true,
      onPick: (option) {
        _set(option?['value']);
        Navigator.of(sheet).pop();
      },
    ),
  );

  void _write(BuildContext context, Object? value) {
    final type = definition['type'],
        max = (definition['constraints'] as Json?)?['max_length'] as int?;
    final field = TextEditingController(
      text: value is List ? value.join(', ') : value?.toString() ?? '',
    );
    showSheet<void>(context, (sheet) {
      final t = context.t;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SheetTitle(
            name,
            sub: type == 'tags' ? t.tagsHint : names(definition['help'] as String? ?? ''),
          ),
          Container(
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: context.c.bg,
              borderRadius: BorderRadius.circular(Radii.m),
              border: Border.all(color: context.c.brand, width: 2),
            ),
            child: TextField(
              controller: field,
              autofocus: true,
              maxLength: max,
              minLines: type == 'textarea' ? 4 : 1,
              maxLines: type == 'textarea' ? 8 : (type == 'text' ? 3 : 1),
              keyboardType: switch (type) {
                'url' => TextInputType.url,
                'number' => TextInputType.number,
                'textarea' => TextInputType.multiline,
                _ => TextInputType.text,
              },
              style: Ty.body.on(context.c.ink),
              decoration: InputDecoration(
                isCollapsed: true,
                border: InputBorder.none,
                counterStyle: Ty.cap.on(context.c.ink3),
              ),
            ),
          ),
          const SizedBox(height: 14),
          BigButton(
            t.done,
            onTap: () {
              final text = field.text.trim();
              _set(switch (type) {
                'number' => num.tryParse(text),
                'tags' => [
                  for (final tag in text.split(RegExp('[,，\n]')))
                    if (tag.trim().isNotEmpty) tag.trim().replaceFirst('#', ''),
                ],
                _ => text,
              });
              Navigator.of(sheet).pop();
            },
          ),
        ],
      );
    });
  }
}

/// The choices of a setting. Boards, playlists and the like come from the network, with a search.
class _Choices extends ConsumerStatefulWidget {
  const _Choices({
    required this.title,
    required this.given,
    required this.source,
    required this.channelId,
    required this.now,
    required this.shut,
    required this.needed,
    required this.onPick,
  });

  final String title, channelId;
  final List<Json> given;
  final String? source;
  final Object? now;
  final bool Function(Object?) shut;
  final bool needed;
  final ValueChanged<Json?> onPick;

  @override
  ConsumerState<_Choices> createState() => _ChoicesState();
}

class _ChoicesState extends ConsumerState<_Choices> {
  late List<Json>? _rows = widget.given.isEmpty && widget.source != null ? null : widget.given;
  final _search = TextEditingController();
  Timer? _wait;
  Object? _error;

  @override
  void initState() {
    super.initState();
    if (_rows == null) _load();
  }

  @override
  void dispose() {
    _wait?.cancel();
    _search.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final asked = _search.text.trim();
    try {
      final answer = await ref.read(apiProvider).get(
        '/accounts/${widget.channelId}/publishing-options/${widget.source}',
        {'search': asked, 'limit': 50},
      );
      if (!mounted || asked != _search.text.trim()) return;
      setState(() {
        _error = null;
        _rows = (answer['options'] as List? ?? const []).cast<Json>();
      });
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = context.t, rows = _rows;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetTitle(widget.title),
        if (widget.source != null && widget.given.isEmpty) ...[
          SearchField(
            controller: _search,
            hint: t.search,
            onChanged: (_) {
              _wait?.cancel();
              _wait = Timer(const Duration(milliseconds: 350), _load);
            },
          ),
          const SizedBox(height: 8),
        ],
        if (_error != null)
          TroubleBox(_error!, onRetry: _load)
        else if (rows == null)
          const Skeleton([48, 48, 48])
        else if (rows.isEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 28),
            child: Text(
              t.nothingFound,
              textAlign: TextAlign.center,
              style: Ty.sub.on(context.c.ink3),
            ),
          )
        else
          Flexible(
            child: ListView(
              shrinkWrap: true,
              children: [
                if (!widget.needed)
                  PmRow(
                    title: t.none,
                    end: Tick(widget.now == null || widget.now == ''),
                    onTap: () => widget.onPick(null),
                  ),
                for (final o in rows)
                  Opacity(
                    opacity: widget.shut(o['value']) ? .45 : 1,
                    child: PmRow(
                      title: o['label'] as String? ?? '${o['value']}',
                      end: Tick(o['value'] == widget.now),
                      onTap: widget.shut(o['value']) ? null : () => widget.onPick(o),
                    ),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}
