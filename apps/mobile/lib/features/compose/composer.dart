import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:dio/dio.dart';
import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../models/people.dart';
import '../../models/post.dart';
import 'channel_settings.dart';
import 'kept.dart';

/// A picture or film of the post: already on the server, or on its way there.
class Attachment {
  Attachment.saved(Json this.raw)
    : id = raw['id'] as String,
      file = null,
      mime = raw['mime_type'] as String? ?? '';
  Attachment.local(XFile this.file) : raw = null, mime = _mime(file);

  /// One that is on the server and of which only the id is known.
  Attachment.known(String this.id)
    : raw = {'id': id, 'mime_type': 'image/jpeg', 'url': '/media/$id'},
      file = null,
      mime = 'image/jpeg';

  factory Attachment.kept(Json j, String folder) {
    final raw = j['raw'] as Json?;
    final item = raw != null
        ? Attachment.saved(raw)
        : Attachment.local(
            XFile(
              '$folder/${j['path']}',
              name: j['name'] as String?,
              mimeType: j['mime'] as String?,
            ),
          );
    return item
      ..id = j['id'] as String?
      ..alt = j['alt'] as String? ?? ''
      ..coverAt = j['cover_at'] as int?
      ..photo = j['photo'] == null ? null : Attachment.kept(j['photo'] as Json, folder);
  }

  Json get json => {
    'raw': raw,
    'path': file?.path.split('/').last,
    'name': file?.name,
    'mime': mime,
    'id': id,
    'alt': alt,
    'cover_at': coverAt,
    'photo': photo?.json,
  };

  final Json? raw;
  final XFile? file;
  final String mime;
  String? id;
  double progress = 0;

  /// Refused by the server, or waiting for a connection.
  bool failed = false, waiting = false;
  String alt = '';

  /// A film's cover: a moment of it in milliseconds, or a picture of its own. Null leaves it as it is.
  int? coverAt;
  Attachment? photo;

  bool get pending => id == null && !failed && !waiting;
  int? get cover => coverAt ?? raw?['thumbnail_timestamp_ms'] as int?;
  bool get isVideo => mime.startsWith('video/');
  Media? get media => raw == null ? null : Media.of(raw!);

  Json get input {
    final r = raw;
    return {
      'media_id': id,
      if (r?['role'] case final String role) 'role': role,
      if (alt.isNotEmpty || r?['alt_text'] != null) 'alt_text': alt,
      'thumbnail_timestamp_ms': ?cover,
      if (r?['settings'] case final Json settings) 'settings': settings,
    };
  }

  /// Brings the file to the server; [onStep] is called whenever the ring should move.
  Future<void> send(Api api, String workspaceId, VoidCallback onStep) async {
    failed = waiting = false;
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
    } on ApiError catch (e) {
      e.passing ? waiting = true : failed = true;
    } on DioException catch (e) {
      final status = e.response?.statusCode ?? 500;
      status >= 500 ? waiting = true : failed = true;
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

  factory Part.kept(Json j, String folder) => Part(
    id: j['id'] as String?,
    text: j['text'] as String,
    media: [for (final m in j['media'] as List) Attachment.kept(m as Json, folder)],
    raw: j['raw'] as Json,
  );

  Json get json => {
    'id': id,
    'text': text,
    'raw': raw,
    'media': [for (final m in media) m.json],
  };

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
  Version({this.text, this.format, this.byPerson = false, Json? settings, this.raw})
    : settings = settings ?? {};

  factory Version.of(Json r) {
    final segments = (r['segments'] as List? ?? const []).cast<Json>();
    return Version(
      text: segments.length == 1 ? segments.first['body_override'] as String? : null,
      format: r['format_locked'] == true ? r['output_profile'] as String? : null,
      byPerson: r['delivery_mode'] == 'reminder',
      settings: {...?(r['settings'] as Json?)},
      raw: r,
    );
  }

  factory Version.kept(Json j) => Version(
    text: j['text'] as String?,
    format: j['format'] as String?,
    settings: j['settings'] as Json,
    raw: j['raw'] as Json?,
  );

  Json get json => {'text': text, 'format': format, 'settings': settings, 'raw': raw};

  /// The same for a new post: its parts are not in the server's list yet.
  Version loose(Map<String, String> partNames, {Object? was}) {
    final old = raw;
    if (old == null) return this;
    return Version(
      text: text,
      format: format,
      settings: settings,
      raw: {
        for (final key in ['target_key', 'profile', 'title', 'description'])
          if (key != 'title' || old[key] != was) key: old[key],
        'segments': [
          for (final s in (old['segments'] as List? ?? const []).cast<Json>())
            {
              ...s,
              'publication_segment_id':
                  partNames[s['publication_segment_id']] ?? s['publication_segment_id'],
              if (s['source_overrides'] case final List sources)
                'source_overrides': [
                  for (final o in sources.cast<Json>())
                    {
                      ...o,
                      if (partNames[o['publication_segment_id']] case final String name)
                        'publication_segment_id': name,
                    },
                ],
            },
        ],
      },
    );
  }

  /// Null follows the shared text.
  String? text;

  /// Null lets the server choose what fits the media.
  String? format;

  /// The person posts it; PostMovo reminds them.
  bool byPerson;
  final Json settings;
  final Json? raw;

  /// Threads joined or rearranged on the computer keep their arrangement.
  bool get arranged {
    final segments = (raw?['segments'] as List? ?? const []).cast<Json>();
    bool own(Json s) =>
        s['media_inherited'] == false ||
        (s['settings'] as Json? ?? const {}).isNotEmpty ||
        (s['title_override'] != null && s['title_override'] != raw?['title']) ||
        ['body', 'description', 'url'].any((k) => s['${k}_override'] != null);
    return segments.any((s) => (s['source_overrides'] as List? ?? const []).isNotEmpty) ||
        (segments.length > 1 && segments.any(own));
  }

  /// [title] names the whole post; a channel that had the old one, [was], follows it.
  Json input(String channelId, List<Part> parts, {String title = '', Object? was}) {
    final old = raw, there = {for (final p in parts) p.id};
    // A part that was taken away has no words of its own anywhere any more.
    final segments = [
      for (final s in (old?['segments'] as List? ?? const []).cast<Json>())
        if (there.contains(s['publication_segment_id'])) s,
    ];
    return {
      'social_account_id': channelId,
      if (old != null) ...{
        'target_key': old['target_key'],
        'profile': old['profile'],
        'title': old['title'] == null || old['title'] == was ? title : old['title'],
        'description': old['description'],
        'schedule_override': ?old['schedule_override'],
      },
      'output_profile': ?format,
      'delivery_mode': byPerson ? 'reminder' : 'automatic',
      'format_locked': format != null,
      'settings': settings,
      // Without this the server lays the parts out itself: one after the other, or as one text.
      if (arranged || text != null || (parts.length == 1 && segments.isNotEmpty))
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
              if (s['title_override'] != old?['title']) 'title_override': ?s['title_override'],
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
  String? get platform => raw['platform'] as String?;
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

/// Settings that take a picture as the cover of a film.
const coverPictures = {'cover_media_id', 'thumbnail_media_id'};

/// `kept`: the phone has it, the server will get it with the next connection.
enum SaveState { fresh, dirty, saving, saved, kept, failed }

/// The post being written: its parts, its channels, and how it gets to the server.
class Composer extends ChangeNotifier {
  Composer(this.api, this.workspaceId, {this.box, String? key, this.offline})
    : key = key ?? Outbox.newKey();

  /// Goes on where the phone's own copy ends.
  factory Composer.kept(Api api, Kept kept, Outbox box, {bool Function()? offline}) {
    final raw = kept.raw,
        post = Composer(api, kept.workspaceId, box: box, key: kept.key, offline: offline);
    post
      ..saved = kept.saved
      ..parts = [for (final p in raw['parts'] as List) Part.kept(p as Json, kept.folder)]
      ..at = DateTime.tryParse(raw['at'] as String? ?? '')?.toLocal()
      ..state = kept.dirty ? SaveState.kept : SaveState.saved
      ..theirs = kept.theirs
      ..wish = kept.wish
      ..late = kept.late
      ..refused = kept.refused
      ..fromIdea = raw['idea'] as Json?
      .._creating = raw['creating'] as Json?;
    post.channels.addAll(kept.channels);
    (raw['versions'] as Json).forEach((id, v) => post.versions[id] = Version.kept(v as Json));
    return post;
  }

  final Api api;
  final String workspaceId, key;

  /// Where the phone keeps what the server does not have. Null for a mere look at a post.
  final Outbox? box;
  final bool Function()? offline;

  Json? saved;
  List<Part> parts = [Part()];
  final List<String> channels = [];
  final Map<String, Version> versions = {};
  Map<String, Fit> fits = {};
  DateTime? at;
  SaveState state = SaveState.fresh;
  ApiError? trouble;

  /// The post as somebody else left it while this one was changed here.
  Json? theirs;
  Wish? wish;
  DateTime? late;
  String? refused;

  /// The idea this post is made of: workspace_id, item_id and expected_revision for the link back.
  Json? fromIdea;

  /// The first request of a new post, until its answer is there.
  Json? _creating;

  Timer? _saveSoon, _checkSoon, _keepSoon, _again;
  Future<void>? _running;
  int _changes = 0, _checks = 0;
  bool _gone = false;

  String? get id => saved?['id'] as String?;
  bool get planned => saved?['status'] == 'scheduled';
  bool get empty => parts.every((p) => p.text.trim().isEmpty && p.media.isEmpty);
  bool get uploading => parts.any((p) => p.media.any((m) => m.pending));
  bool get waiting => _all.any((m) => m.waiting);
  bool get changed =>
      state == SaveState.dirty || state == SaveState.failed || state == SaveState.kept;
  String get mediaMark => [
    for (final p in parts)
      for (final m in p.media) '${m.id ?? m.hashCode} ${m.cover} ${m.alt}',
  ].join('|');
  Iterable<Attachment> get _all sync* {
    for (final p in parts) {
      for (final m in p.media) {
        yield m;
        if (m.photo case final Attachment photo) yield photo;
      }
    }
  }

  Part get first => parts.first;

  /// Whether a channel posts the parts one after the other. The others get them as one text.
  bool threaded(String channelId) =>
      parts.length > 1 && (fits[channelId]?.format ?? '').endsWith('.thread');

  /// A post can go on in another part where a channel has threads and nobody has words of their own.
  bool get canGoOn =>
      channels.every((ch) => versions[ch]?.text == null && !(versions[ch]?.arranged ?? false)) &&
      (parts.length > 1 || channels.any((ch) => _thread(ch) != null));

  String? _thread(String channelId) => [
    for (final f in fits[channelId]?.formats ?? const <Json>[])
      if ((f['output_profile'] as String).endsWith('.thread')) f['output_profile'] as String,
  ].firstOrNull;

  void addPart([int? at, Part? part]) {
    parts = [...parts]..insert(at ?? parts.length, part ?? Part());
    for (final ch in channels) {
      if (_thread(ch) case final String thread) version(ch).format = thread;
    }
    touch();
  }

  /// Gives back what was in it, for an undo.
  Part removePart(int i) {
    final old = parts[i];
    parts = [...parts]..removeAt(i);
    if (parts.length == 1) {
      for (final ch in channels) {
        if (version(ch).format?.endsWith('.thread') ?? false) version(ch).format = null;
      }
    }
    touch();
    return Part(text: old.text, media: old.media, raw: old.raw);
  }

  Version version(String channelId) => versions[channelId] ??= Version();
  String textOf(String channelId) =>
      versions[channelId]?.text ?? parts.map((p) => p.text).join('\n\n');

  Future<void> open(String id) async => take(await api.get('/publications/$id'));

  /// Fills it without asking the channels.
  void look(Json raw) => _take(raw, fill: true, quiet: true);

  /// Shows the post as the server has it.
  void take(Json raw) => _take(raw, fill: true);

  /// Starts a new post from one that is there: everything but its time.
  void copy(Json raw) {
    take(raw);
    detach();
    at = null;
    touch();
  }

  /// Makes a post of its own out of it, with nothing the server knows.
  void detach() {
    final names = {
      for (final (i, p) in parts.indexed)
        if (p.id != null) p.id!: 'p$i',
    };
    final was = saved?['title'];
    saved = theirs = wish = late = refused = _creating = null;
    parts = [for (final p in parts) Part(text: p.text, media: p.media, raw: p.raw)];
    for (final e in [...versions.entries]) {
      versions[e.key] = e.value.loose(names, was: was);
    }
    state = SaveState.dirty;
  }

  void _take(Json raw, {bool fill = false, bool quiet = false}) {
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
      if (!quiet) check();
    } else {
      // The parts keep their pictures and what was typed meanwhile; only the names come from the server.
      final rows = (raw['segments'] as List? ?? const []).cast<Json>();
      parts = [
        for (final (i, p) in parts.indexed)
          Part(
            id: i < rows.length ? rows[i]['id'] as String : null,
            text: p.text,
            media: p.media,
            raw: i < rows.length ? rows[i] : const {},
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
          : Version(
              text: old.text,
              format: old.format,
              byPerson: old.byPerson,
              settings: old.settings,
              raw: r,
            );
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
    wish = late = refused = null;
    notifyListeners();
    check();
    _keepSoon ??= Timer(const Duration(milliseconds: 250), () => unawaited(keep()));
    // A planned post only changes when the person says so.
    if (!save || planned || theirs != null) return;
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

  /// The first line names the post, on YouTube to everybody. It follows the text until somebody
  /// gives the post a name of its own.
  String get title {
    final own = first.raw['title'] as String? ?? '', now = saved?['title'] as String? ?? '';
    if (own.isNotEmpty) return own;
    final before =
        ((saved?['segments'] as List?)?.firstOrNull as Json?)?['body'] as String? ??
        saved?['source_text'] as String? ??
        '';
    final follows = now == 'Untitled publication' || _firstLine(before).startsWith(now);
    return follows ? _firstLine(first.text) : now;
  }

  static String _firstLine(String text) =>
      text.trim().split('\n').first.replaceAll(RegExp('[*_#`~]'), '').trim();

  Json _body() => {
    'title': title,
    'creation_preset': saved?['creation_preset'] ?? 'post',
    'content_profile': saved?['content_profile'] ?? '',
    'source_text': parts.map((p) => p.text).join('\n\n'),
    'segments': [for (final (i, p) in parts.indexed) p.input(i)],
    'renditions': [
      for (final ch in channels) version(ch).input(ch, parts, title: title, was: saved?['title']),
    ],
  };

  /// Writes everything the server does not have into the phone.
  Future<void> keep() async {
    _keepSoon?.cancel();
    _keepSoon = null;
    final box = this.box;
    if (box == null) return;
    final done = state == SaveState.saved || state == SaveState.fresh;
    if ((done &&
            theirs == null &&
            late == null &&
            refused == null &&
            !_all.any((m) => m.id == null)) ||
        (empty && id == null)) {
      return box.drop(key);
    }
    await box.put(key, {
      'kind': 'post',
      'workspace_id': workspaceId,
      'saved': saved,
      'parts': [for (final p in parts) p.json],
      'channels': [...channels],
      'versions': {for (final e in versions.entries) e.key: e.value.json},
      'at': at?.iso,
      'dirty': !done || _all.any((m) => m.id == null),
      'theirs': theirs,
      'wish': wish?.json,
      'late': late?.iso,
      'refused': refused,
      'idea': fromIdea,
      'creating': _creating,
    });
  }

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
    if (theirs != null) throw const ApiError(Trouble.conflict);
    if (offline?.call() ?? false) _missed(const ApiError(Trouble.offline));
    state = SaveState.saving;
    if (!_gone) notifyListeners();
    try {
      final time = plan ?? (saved?['scheduled_at'] == null ? null : at);
      Json answer;
      if (id == null) {
        final again = _creating != null;
        final first = _creating ??= {
          'key': Outbox.newKey(),
          'body': {..._body(), 'workspace_id': workspaceId, 'scheduled_at': ?plan?.iso},
        };
        await keep();
        answer = await api.postOnce('/publications', first['key'] as String, first['body']);
        _creating = null;
        if (again) {
          // The first try may have arrived with an older text; what is here now follows.
          _take(answer);
          await _link();
          return await _store(plan);
        }
      } else {
        answer = await api.put('/publications/$id', {
          ..._body(),
          'expected_revision': saved!['revision'],
          if (time != null && time.isAfter(DateTime.now())) 'scheduled_at': time.iso,
        });
      }
      _settled(answer, mark);
      await _link();
    } on ApiError catch (e) {
      if (!e.passing) _creating = null;
      if (id != null && (e.trouble == Trouble.conflict || e.trouble == Trouble.gone)) {
        if (await _meet(plan, mark)) return;
      }
      _missed(e);
    }
  }

  void _settled(Json answer, int mark) {
    state = _changes == mark ? SaveState.saved : SaveState.dirty;
    trouble = null;
    _take(answer);
    if (_changes != mark && !planned && !_gone) {
      touch();
    } else {
      unawaited(keep());
    }
  }

  Never _missed(ApiError e) {
    state = e.passing ? SaveState.kept : SaveState.failed;
    trouble = e;
    unawaited(keep());
    if (!_gone) {
      notifyListeners();
      _again?.cancel();
      if (e.passing && !planned) _again = Timer(const Duration(seconds: 20), retry);
    }
    throw e;
  }

  /// The connection may be back: sends what a missing one left here.
  void retry() {
    if (_gone) return;
    for (final m in _all.where((m) => m.waiting).toList()) {
      unawaited(upload(m));
    }
    if (state == SaveState.kept && !planned && !empty && theirs == null) {
      unawaited(store().catchError((_) {}));
    }
  }

  /// Somebody was faster. True when the server has just this already, because only its answer to an
  /// earlier try was lost. What has gone out or been deleted leaves the text here as a new draft.
  Future<bool> _meet(DateTime? plan, int mark) async {
    final Json fresh;
    try {
      fresh = await api.get('/publications/$id');
    } on ApiError catch (e) {
      if (e.trouble != Trouble.gone) return false;
      detach();
      refused = goneMark;
      return false;
    }
    if (_open(fresh) && (fresh['revision'] as int) <= (saved!['revision'] as int)) return false;
    return meet(fresh, plan: plan, mark: mark);
  }

  static bool _open(Json post) => const {'draft', 'scheduled'}.contains(post['status']);

  static const goneMark = 'gone', outMark = 'out', linkMark = 'link';

  /// Why the server refused: its own words, or a mark for what the app says itself.
  static String reasonOf(ApiError e) => e.linkOnX ? linkMark : e.forPeople;

  bool meet(Json fresh, {DateTime? plan, int? mark}) {
    final other = Composer(api, workspaceId)..look(fresh);
    final time = plan ?? at, there = other.at;
    final sameTime = plan == null || (there != null && there.isAtSameMomentAs(time!));
    if (sameTime && jsonEncode(_essence) == jsonEncode(other._essence)) {
      _settled(fresh, mark ?? _changes);
      return true;
    }
    if (_open(fresh)) {
      theirs = fresh;
    } else {
      detach();
      refused = outMark;
    }
    return false;
  }

  /// What a person would call the content of the post.
  Object get _essence {
    Object? bare(Object? v) => v is Json
        ? {
            for (final k in v.keys.toList()..sort())
              if (v[k] != null && v[k] != '' && v[k] != false) k: bare(v[k]),
          }
        : v;
    final on = [...channels]..sort();
    return [
      for (final p in parts)
        [
          p.text.trim(),
          for (final m in p.media) [m.id, m.alt, m.cover ?? 0],
        ],
      for (final ch in on)
        [ch, versions[ch]?.text, versions[ch]?.format, bare(versions[ch]?.settings ?? const {})],
    ];
  }

  /// Takes the version on the server; the one of the phone is given up.
  void adopt() {
    final other = theirs!;
    settle();
    take(other);
    unawaited(keep());
  }

  /// Forgets what is not saved.
  void settle() {
    theirs = wish = late = refused = null;
    _saveSoon?.cancel();
    _keepSoon?.cancel();
    _keepSoon = null;
    for (final p in parts) {
      p.media.removeWhere((m) => m.id == null);
    }
    state = SaveState.saved;
  }

  /// Puts the phone's version over the one on the server.
  void rebase() {
    final other = theirs!;
    theirs = null;
    _take(other);
    touch();
  }

  /// The post an idea became is linked to it. A missing link must not look like a failed save.
  Future<void> _link() async {
    final idea = fromIdea;
    if (idea == null || id == null) return;
    fromIdea = null;
    try {
      await api.post('/scratchpad/drafts/$id', idea);
    } on ApiError {
      // The idea stays in the list; the post is safe.
    }
  }

  /// Plans the post, or sends it at once when [plan] is null.
  Future<void> launch(DateTime? plan) async {
    for (final m in _all.where((m) => m.waiting).toList()) {
      await upload(m);
    }
    if (waiting) _missed(const ApiError(Trouble.offline));
    if (_all.any((m) => m.coverAt != null || m.photo != null)) await _check();
    await store(plan: plan);
    // Not when an earlier try has done it and only its answer was lost.
    if (_open(saved!) && (plan == null || !planned)) {
      final revision = saved!['revision'];
      final act = plan == null ? 'publish-now' : 'schedule';
      await api.postOnce('/publications/$id/$act', '$act-$id-$revision', {
        'expected_revision': revision,
      });
    }
    wish = null;
    state = SaveState.saved;
    await keep();
  }

  /// The key was pressed without a connection: remembered, and done when the phone is online.
  Future<void> remember(DateTime? plan) async {
    wish = Wish(at: plan, pressed: DateTime.now());
    late = refused = null;
    if (state == SaveState.saved) state = SaveState.kept;
    await keep();
  }

  /// Sends a post nobody has open. False while the connection is still missing.
  Future<bool> deliver() async {
    _gone = true;
    final pressed = wish;
    try {
      if (pressed != null && pressed.passed) {
        late = pressed.at ?? pressed.pressed;
        wish = null;
        // A planned post stays as it was; a draft at least reaches the other devices.
        planned ? await keep() : await _bring();
        return true;
      }
      if (pressed != null) {
        await launch(pressed.at);
      } else {
        await _bring();
      }
      return true;
    } on ApiError catch (e) {
      if (e.passing || e.trouble == Trouble.signedOut) return false;
      wish = null;
      if (theirs == null) refused ??= reasonOf(e);
      await keep();
      return true;
    }
  }

  Future<void> _bring() async {
    for (final m in _all.where((m) => m.id == null).toList()) {
      await upload(m);
    }
    await store();
    if (_all.any((m) => m.failed)) refused = '';
    if (waiting) state = SaveState.kept;
    await keep();
  }

  // ---- what the channels say ----

  void check() {
    if (_gone) return;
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
      if (mark != _checks) return;
      fits = {
        for (final a in (answer['accounts'] as List? ?? const []).cast<Json>())
          a['account_id'] as String: Fit(a),
      };
      final filled = _fill(), covered = _cover();
      if (_gone) return;
      filled || covered ? touch() : notifyListeners();
    } on ApiError {
      // The limits come back with the next change; writing goes on without them.
    }
  }

  /// Writes down the choice a needed setting shows by itself: the server counts only what is sent.
  bool _fill() {
    var changed = false;
    for (final ch in channels) {
      final fit = fits[ch], values = version(ch).settings;
      if (fit == null) continue;
      for (final s in fit.settings.where((s) => ChannelSettings.applies(s, fit, values)).toList()) {
        final key = s['key'] as String, own = s['default'];
        if (s['required'] != true || values.containsKey(key) || own == null || own == '') continue;
        values[key] = own;
        changed = true;
      }
    }
    return changed;
  }

  /// Gives the chosen cover to every channel with a setting for it. True when that changed something.
  bool _cover() {
    final film = first.media.where((m) => m.isVideo).firstOrNull;
    if (film == null || (film.coverAt == null && film.photo == null)) return false;
    var changed = false;
    for (final ch in channels) {
      final fit = fits[ch], values = version(ch).settings;
      if (fit == null) continue;
      void set(String key, Object? value) {
        if (values[key] == value) return;
        value == null ? values.remove(key) : values[key] = value;
        changed = true;
      }

      for (final s in fit.settings.where((s) => ChannelSettings.applies(s, fit, values))) {
        final key = s['key'] as String;
        if (s['control'] == 'cover_frame') set(key, film.photo == null ? film.coverAt : null);
        // A picture that is still on its way is set with the next check.
        if (coverPictures.contains(key) && (film.photo == null || film.photo!.id != null)) {
          set(key, film.photo?.id);
        }
      }
    }
    return changed;
  }

  // ---- pictures and films ----

  /// Picks from the phone move into its own folder first: the cache may be emptied any time.
  Future<Attachment> _own(XFile file) async =>
      Attachment.local(box == null ? file : await box!.take(key, file));

  Future<void> attach(List<XFile> files, {Part? to}) async {
    final added = [for (final f in files) await _own(f)];
    if (_gone) return;
    (to ?? first).media.addAll(added);
    touch(save: false);
    await Future.wait(added.map(upload));
  }

  /// Another film in the place of this one.
  Future<Attachment> replace(Attachment old, XFile file) async {
    final fresh = await _own(file);
    for (final p in parts) {
      final i = p.media.indexOf(old);
      if (i >= 0) p.media[i] = fresh;
    }
    touch(save: false);
    unawaited(upload(fresh));
    return fresh;
  }

  void coverFrame(Attachment film, int at) {
    film
      ..coverAt = at
      ..photo = null;
    _cover();
    touch();
  }

  Future<void> coverPhoto(Attachment film, XFile file) async {
    final photo = await _own(file);
    film
      ..photo = photo
      ..coverAt = null;
    touch(save: false);
    await upload(photo);
  }

  Future<void> upload(Attachment a) async {
    await a.send(api, workspaceId, () => _gone ? null : notifyListeners());
    if (_gone) return;
    if (!_all.contains(a)) return;
    a.id != null ? touch() : unawaited(keep());
    if (a.waiting) {
      _again?.cancel();
      _again = Timer(const Duration(seconds: 20), retry);
    }
  }

  void remove(Attachment a) {
    for (final p in parts) {
      p.media.remove(a);
    }
    touch();
  }

  void reorder(Part part, int from, int to) {
    final media = part.media, item = media.removeAt(from);
    media.insert(to, item);
    touch();
  }

  @override
  void dispose() {
    _gone = true;
    _saveSoon?.cancel();
    _checkSoon?.cancel();
    _again?.cancel();
    if (_keepSoon != null) unawaited(keep());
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

int? textLimit(Composer composer, Channel ch) {
  final limit =
      composer.fits[ch.id]?.textLimit ??
      (ch.platform == 'x' && ch.longPosts ? 25000 : _limits[ch.platform]);
  return limit == null || limit <= 0 ? null : limit;
}

/// The least room left over the channels of a shared text; null without a limit.
int? roomLeft(Composer composer, List<Channel> chosen, {String? only}) {
  int? least;
  for (final ch in chosen) {
    if (only != null && ch.id != only) continue;
    if (only == null && composer.versions[ch.id]?.text != null) continue;
    final limit = textLimit(composer, ch);
    if (limit == null) continue;
    for (final text
        in composer.threaded(ch.id)
            ? composer.parts.map((p) => p.text)
            : [composer.textOf(ch.id)]) {
      final left = limit - textLength(ch.platform, text);
      if (least == null || left < least) least = left;
    }
  }
  return least;
}
