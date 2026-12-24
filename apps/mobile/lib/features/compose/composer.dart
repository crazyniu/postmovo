import 'dart:async';
import 'dart:io';
import 'dart:math';

import 'package:dio/dio.dart';
import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../models/people.dart';
import '../../models/post.dart';

/// A picture or film of the post: already on the server, or on its way there.
class Attachment {
  Attachment.saved(Json this.raw)
    : id = raw['id'] as String,
      file = null,
      mime = raw['mime_type'] as String? ?? '';
  Attachment.local(XFile this.file) : raw = null, mime = _mime(file);

  final Json? raw;
  final XFile? file;
  final String mime;
  String? id;
  double progress = 0;
  bool failed = false;
  String alt = '';

  bool get isVideo => mime.startsWith('video/');
  Media? get media => raw == null ? null : Media.of(raw!);

  Json get input {
    final r = raw;
    return {
      'media_id': id,
      if (r?['role'] case final String role) 'role': role,
      if (alt.isNotEmpty || r?['alt_text'] != null) 'alt_text': alt,
      if (r?['thumbnail_timestamp_ms'] case final int at) 'thumbnail_timestamp_ms': at,
      if (r?['settings'] case final Json settings) 'settings': settings,
    };
  }

  /// Brings the file to the server; [onStep] is called whenever the ring should move.
  Future<void> send(Api api, String workspaceId, VoidCallback onStep) async {
    failed = false;
    progress = 0;
    onStep();
    try {
      final from = File(file!.path), size = await from.length();
      final session = await api.post('/media/upload-session', {
        'filename': file!.name,
        'mime_type': mime,
        'size': size,
        'source': 'upload',
        'workspace_id': workspaceId,
      });
      if (session['deduped'] == true) {
        id = session['media_id'] as String;
        return onStep();
      }
      final plan = session['upload'] as Json,
          url = Uri.parse(serverUrl).resolve(plan['url'] as String);
      final own = url.toString().startsWith('$serverUrl/');
      await Dio().requestUri<void>(
        url,
        data: from.openRead(),
        options: Options(
          method: plan['method'] as String,
          headers: {
            ...?(plan['headers'] as Json?),
            // Only our own server may see the sign-in, never the storage behind it.
            if (own) 'Authorization': api.dio.options.headers['Authorization'],
            Headers.contentLengthHeader: size,
            Headers.contentTypeHeader: mime,
          },
        ),
        onSendProgress: (sent, _) {
          final now = size == 0 ? 1.0 : min(sent / size, 1.0);
          if (now - progress < .02 && now < 1) return;
          progress = now;
          onStep();
        },
      );
      final done = await api.post('/media/upload-session/${session['media_id']}/complete', {
        'workspace_id': workspaceId,
        'accept_pending': true,
      });
      id = done['id'] as String;
    } catch (_) {
      failed = true;
    }
    onStep();
  }

  static String _mime(XFile f) {
    if (f.mimeType case final String type when type.isNotEmpty) return type;
    return switch (f.name.split('.').last.toLowerCase()) {
      'png' => 'image/png',
      'gif' => 'image/gif',
      'webp' => 'image/webp',
      'heic' || 'heif' => 'image/heic',
      'mp4' || 'm4v' => 'video/mp4',
      'mov' => 'video/quicktime',
      'webm' => 'video/webm',
      _ => 'image/jpeg',
    };
  }
}

/// One text of the post. Threads written on the computer have several.
class Part {
  Part({this.id, this.text = '', List<Attachment>? media, this.raw = const {}})
    : media = media ?? [];

  factory Part.of(Json j) => Part(
    id: j['id'] as String,
    text: j['body'] as String? ?? '',
    media: [
      for (final m in j['media'] as List? ?? const [])
        Attachment.saved(m as Json)..alt = m['alt_text'] as String? ?? '',
    ],
    raw: j,
  );

  final String? id;
  final Json raw;
  String text;
  final List<Attachment> media;

  Json input(int i) => {
    'id': id ?? 'p$i',
    'body': text,
    'title': raw['title'] ?? '',
    'description': raw['description'] ?? '',
    'url': ?(raw['url'] == '' ? null : raw['url']),
    'settings': raw['settings'] ?? const <String, dynamic>{},
    'media': [
      for (final m in media)
        if (m.id != null) m.input,
    ],
  };
}

/// What one channel does differently.
class Version {
  Version({this.text, this.format, Json? settings, this.raw}) : settings = settings ?? {};

  factory Version.of(Json r) {
    final segments = (r['segments'] as List? ?? const []).cast<Json>();
    return Version(
      text: segments.length == 1 ? segments.first['body_override'] as String? : null,
      format: r['format_locked'] == true ? r['output_profile'] as String? : null,
      settings: {...?(r['settings'] as Json?)},
      raw: r,
    );
  }

  /// Null follows the shared text.
  String? text;

  /// Null lets the server choose what fits the media.
  String? format;
  final Json settings;
  final Json? raw;

  /// Threads joined or rearranged on the computer keep their arrangement.
  bool get arranged {
    final segments = (raw?['segments'] as List? ?? const []).cast<Json>();
    return segments.length > 1 ||
        segments.any((s) => (s['source_overrides'] as List? ?? const []).isNotEmpty);
  }

  Json input(String channelId, List<Part> parts) {
    final old = raw, segments = (old?['segments'] as List? ?? const []).cast<Json>();
    return {
      'social_account_id': channelId,
      if (old != null) ...{
        'target_key': old['target_key'],
        'profile': old['profile'],
        'title': old['title'],
        'description': old['description'],
        'schedule_override': ?old['schedule_override'],
      },
      'output_profile': ?format,
      'format_locked': format != null,
      'settings': settings,
      if (arranged || (parts.length == 1 && (text != null || segments.isNotEmpty)))
        'segments': [
          if (segments.isEmpty)
            {
              'publication_segment_id': parts.first.id ?? 'p0',
              'body_override': ?text,
              'media_inherited': true,
            },
          for (final s in segments)
            {
              'publication_segment_id': s['publication_segment_id'],
              'source_overrides': ?s['source_overrides'],
              'body_override': ?(arranged ? s['body_override'] : text),
              'title_override': ?s['title_override'],
              'description_override': ?s['description_override'],
              'url_override': ?s['url_override'],
              'media_inherited': s['media_inherited'] != false,
              'settings': s['settings'] ?? const <String, dynamic>{},
              if (s['media_inherited'] == false)
                'media': [
                  for (final m in s['media'] as List? ?? const [])
                    Attachment.saved(m as Json).input,
                ],
            },
        ],
    };
  }
}

/// What the server says about the post on one channel: limits, formats, settings, what is wrong.
class Fit {
  Fit(this.raw);

  final Json raw;

  String get format => raw['output_profile'] as String? ?? '';
  String get label => raw['label'] as String? ?? '';
  List<Json> get formats => [
    for (final f in raw['available_formats'] as List? ?? const [])
      if ((f as Json)['compatible'] == true || f['output_profile'] == format) f,
  ];
  List<Json> get settings => (raw['settings'] as List? ?? const []).cast<Json>();
  int? get textLimit => ((raw['content'] as Json?)?['body'] as Json?)?['max_length'] as int?;
  List<Json> get issues => (raw['issues'] as List? ?? const []).cast<Json>();
  Iterable<Json> get errors => issues.where((i) => i['severity'] == 'error');
  Map<String, List<Json>> get options => {
    for (final e in (raw['dynamic_options'] as Json? ?? const {}).entries)
      e.key: (e.value as List? ?? const []).cast<Json>(),
  };
}

enum SaveState { fresh, dirty, saving, saved, failed }

/// The post being written: its parts, its channels, and how it gets to the server.
class Composer extends ChangeNotifier {
  Composer(this.api, this.workspaceId);

  final Api api;
  final String workspaceId;

  Json? saved;
  List<Part> parts = [Part()];
  final List<String> channels = [];
  final Map<String, Version> versions = {};
  Map<String, Fit> fits = {};
  DateTime? at;
  SaveState state = SaveState.fresh;
  ApiError? trouble;

  Timer? _saveSoon, _checkSoon;
  Future<void>? _running;
  int _changes = 0, _checks = 0;

  /// Runs once when the server has the post for the first time.
  Future<void> Function(String id)? onCreated;
  bool _gone = false;

  String? get id => saved?['id'] as String?;
  bool get planned => saved?['status'] == 'scheduled';
  bool get empty => parts.every((p) => p.text.trim().isEmpty && p.media.isEmpty);
  bool get uploading => parts.any((p) => p.media.any((m) => m.id == null && !m.failed));
  bool get changed => state == SaveState.dirty || state == SaveState.failed;
  Part get first => parts.first;

  Version version(String channelId) => versions[channelId] ??= Version();
  String textOf(String channelId) =>
      versions[channelId]?.text ?? parts.map((p) => p.text).join('\n\n');

  Future<void> open(String id) async => _take(await api.get('/publications/$id'), fill: true);

  /// Starts a new post from one that is there: text, pictures and channels, no time.
  void copy(Json raw) {
    parts = [for (final s in raw['segments'] as List? ?? const []) Part.of(s as Json)]
        .map((p) => Part(text: p.text, media: p.media))
        .toList();
    if (parts.isEmpty) parts = [Part()];
    channels.addAll([
      for (final r in raw['renditions'] as List? ?? const [])
        (r as Json)['social_account_id'] as String,
    ]);
    touch();
  }

  void _take(Json raw, {bool fill = false}) {
    saved = raw;
    if (fill) {
      parts = [for (final s in raw['segments'] as List? ?? const []) Part.of(s as Json)];
      if (parts.isEmpty) parts = [Part(text: raw['source_text'] as String? ?? '')];
      channels
        ..clear()
        ..addAll([
          for (final r in raw['renditions'] as List? ?? const [])
            (r as Json)['social_account_id'] as String,
        ]);
      at = DateTime.tryParse(raw['scheduled_at'] as String? ?? '')?.toLocal();
      state = SaveState.saved;
      check();
    } else {
      // The parts keep their pictures and what was typed meanwhile; only the names come from the server.
      final rows = (raw['segments'] as List? ?? const []).cast<Json>();
      parts = [
        for (final (i, p) in parts.indexed)
          Part(
            id: i < rows.length ? rows[i]['id'] as String : p.id,
            text: p.text,
            media: p.media,
            raw: i < rows.length ? rows[i] : p.raw,
          ),
      ];
    }
    final before = {...versions};
    versions.clear();
    for (final r in (raw['renditions'] as List? ?? const []).cast<Json>()) {
      final channelId = r['social_account_id'] as String,
          fresh = Version.of(r),
          old = before[channelId];
      versions[channelId] = fill || old == null
          ? fresh
          : Version(text: old.text, format: old.format, settings: old.settings, raw: r);
    }
    for (final e in before.entries) {
      versions.putIfAbsent(e.key, () => e.value);
    }
    if (!_gone) notifyListeners();
  }

  /// After every change: shows it, looks what the channels say, saves drafts by itself.
  void touch({bool save = true}) {
    _changes++;
    state = SaveState.dirty;
    notifyListeners();
    check();
    // A planned post only changes when the person says so.
    if (!save || planned) return;
    _saveSoon?.cancel();
    _saveSoon = Timer(const Duration(milliseconds: 1200), () {
      if (!empty) unawaited(store().catchError((_) {}));
    });
  }

  void toggle(String channelId) {
    if (!channels.remove(channelId)) channels.add(channelId);
    touch();
  }

  // ---- saving ----

  Json _body() => {
    'title': saved?['title'] ?? '',
    'creation_preset': saved?['creation_preset'] ?? 'post',
    'content_profile': saved?['content_profile'] ?? '',
    'source_text': parts.map((p) => p.text).join('\n\n'),
    'segments': [for (final (i, p) in parts.indexed) p.input(i)],
    'renditions': [for (final ch in channels) version(ch).input(ch, parts)],
  };

  /// Sends the whole post. Calls made meanwhile wait and send what is newer.
  Future<void> store({DateTime? plan}) async {
    _saveSoon?.cancel();
    while (_running != null) {
      await _running;
    }
    final run = _store(plan);
    _running = run.then<void>((_) {}, onError: (_) {});
    try {
      await run;
    } finally {
      _running = null;
    }
  }

  Future<void> _store(DateTime? plan) async {
    final mark = _changes;
    state = SaveState.saving;
    if (!_gone) notifyListeners();
    try {
      final body = _body();
      final time = plan ?? (saved?['scheduled_at'] == null ? null : at);
      final Json answer;
      if (id == null) {
        answer = await api.post('/publications', {
          ...body,
          'workspace_id': workspaceId,
          'scheduled_at': ?plan?.iso,
        });
        final tell = onCreated;
        onCreated = null;
        // The post is safe already; a missing link back must not look like a failed save.
        if (tell != null) unawaited(tell(answer['id'] as String).catchError((_) {}));
      } else {
        answer = await api.put('/publications/$id', {
          ...body,
          'expected_revision': saved!['revision'],
          if (time != null && time.isAfter(DateTime.now())) 'scheduled_at': time.iso,
        });
      }
      state = _changes == mark ? SaveState.saved : SaveState.dirty;
      trouble = null;
      _take(answer);
      if (_changes != mark && !planned) touch();
    } on ApiError catch (e) {
      state = SaveState.failed;
      trouble = e;
      if (!_gone) notifyListeners();
      rethrow;
    }
  }

  /// Plans the post, or sends it at once when [plan] is null.
  Future<void> launch(DateTime? plan) async {
    await store(plan: plan);
    if (plan != null && planned) return;
    final revision = {'expected_revision': saved!['revision']};
    await api.post('/publications/$id/${plan == null ? 'publish-now' : 'schedule'}', revision);
  }

  // ---- what the channels say ----

  void check() {
    _checkSoon?.cancel();
    if (channels.isEmpty) {
      fits = {};
      return;
    }
    _checkSoon = Timer(const Duration(milliseconds: 500), _check);
  }

  Future<void> _check() async {
    final mark = ++_checks;
    Json segment(int i, Part p, [String? text]) => {
      'id': p.id ?? 'p$i',
      'content': text ?? p.text,
      'settings': p.raw['settings'] ?? const <String, dynamic>{},
      'media': [
        for (final m in p.media)
          if (m.id != null) {'media_id': m.id, 'alt_text': m.alt},
      ],
    };
    try {
      final answer = await api.post('/capabilities/resolve', {
        'account_ids': channels,
        'creation_preset': 'post',
        'segments': [for (final (i, p) in parts.indexed) segment(i, p)],
        'account_segments': {
          for (final ch in channels)
            if (versions[ch]?.text case final String text when parts.length == 1)
              ch: [segment(0, first, text)],
        },
        'account_settings': {for (final ch in channels) ch: version(ch).settings},
        'requested_output_profiles': {
          for (final ch in channels)
            if (versions[ch]?.format case final String format) ch: format,
        },
      });
      if (_gone || mark != _checks) return;
      fits = {
        for (final a in (answer['accounts'] as List? ?? const []).cast<Json>())
          a['account_id'] as String: Fit(a),
      };
      notifyListeners();
    } on ApiError {
      // The limits come back with the next change; writing goes on without them.
    }
  }

  // ---- pictures and films ----

  Future<void> attach(List<XFile> files) async {
    final added = [for (final f in files) Attachment.local(f)];
    first.media.addAll(added);
    touch(save: false);
    await Future.wait(added.map(upload));
  }

  Future<void> upload(Attachment a) async {
    await a.send(api, workspaceId, () => _gone ? null : notifyListeners());
    if (a.id != null && !_gone && parts.any((p) => p.media.contains(a))) touch();
  }

  void remove(Attachment a) {
    for (final p in parts) {
      p.media.remove(a);
    }
    touch();
  }

  void reorder(int from, int to) {
    final media = first.media, item = media.removeAt(from);
    media.insert(to, item);
    touch();
  }

  @override
  void dispose() {
    _gone = true;
    _saveSoon?.cancel();
    _checkSoon?.cancel();
    super.dispose();
  }
}

/// How long a text is for a network. X counts links as 23 and wide letters double; Mastodon links as 23.
int textLength(String platform, String text) {
  final link = RegExp(r'https?://\S+');
  if (platform == 'x') {
    final rest = text.replaceAll(link, ''), links = link.allMatches(text).length;
    return links * 23 +
        rest.runes.fold(
          0,
          (n, r) => n + (r <= 4351 || (r >= 8192 && r <= 8205) || (r >= 8208 && r <= 8223) ? 1 : 2),
        );
  }
  if (platform == 'mastodon') return text.replaceAll(link, 'x' * 23).characters.length;
  return text.characters.length;
}

/// How long a text may be, as `packages/platform-text` has it for the web app.
const _limits = {
  'x': 280, 'threads': 500, 'bluesky': 300, 'mastodon': 500, 'pixelfed': 500, 'instagram': 2200, //
  'tiktok': 2200,
  'facebook': 63206,
  'linkedin': 3000,
  'youtube': 5000,
  'peertube': 5000,
  'pinterest': 800,
  'googlebusiness': 1500,
  'telegram': 4096,
  'discord': 2000,
  'twitch': 500,
  'kick': 500,
  'tumblr': 50000,
  'nostr': 15000, 'dribbble': 10000,
};

/// The least room left over the channels of a shared text; null without a limit.
int? roomLeft(Composer composer, List<Channel> chosen, {String? only}) {
  int? least;
  for (final ch in chosen) {
    if (only != null && ch.id != only) continue;
    if (only == null && composer.versions[ch.id]?.text != null) continue;
    final limit =
        composer.fits[ch.id]?.textLimit ??
        (ch.platform == 'x' && ch.longPosts ? 25000 : _limits[ch.platform]);
    if (limit == null || limit <= 0) continue;
    final left = limit - textLength(ch.platform, composer.textOf(ch.id));
    if (least == null || left < least) least = left;
  }
  return least;
}
