import '../core/api.dart';

enum PostState { draft, planned, sending, live, partly, failed }

class Media {
  const Media({
    required this.id,
    required this.url,
    required this.thumb,
    required this.mime,
    required this.width,
    required this.height,
    required this.milliseconds,
    required this.alt,
  });

  final String id, url, thumb, mime, alt;
  final int width, height, milliseconds;

  bool get isVideo => mime.startsWith('video/');

  factory Media.of(Json j) {
    final url = j['url'] as String? ?? '', poster = j['poster_thumbnail_url'] as String? ?? '';
    return Media(
      id: j['id'] as String,
      url: mediaUrl(url),
      thumb: mediaUrl(poster.isEmpty ? url : poster),
      mime: j['mime_type'] as String? ?? '',
      width: j['width'] as int? ?? 0,
      height: j['height'] as int? ?? 0,
      milliseconds: j['duration_ms'] as int? ?? 0,
      alt: j['alt_text'] as String? ?? '',
    );
  }
}

List<Media> _media(Object? rows) => [
  for (final m in rows as List? ?? const []) Media.of(m as Json),
];

/// The post on one channel.
class Outlet {
  const Outlet({
    required this.id,
    required this.channelId,
    required this.platform,
    required this.name,
    required this.avatar,
    required this.status,
    required this.body,
    required this.media,
    required this.link,
    required this.error,
    required this.errorKind,
    required this.errorAction,
    required this.triesAgain,
    required this.at,
    required this.settings,
    required this.format,
    this.byPerson = false,
    this.ownTime,
    this.remindAt,
  });

  final String id, channelId, platform, name, avatar, status, body, format;
  final List<Media> media;
  final String? link, error, errorKind;

  /// What helps against the failure: `retry`, `edit`, `reconnect`...
  final String errorAction;

  /// The last try failed and PostMovo makes the next one by itself.
  final bool triesAgain;
  final DateTime? at;
  final Json settings;

  /// The person posts it; PostMovo only reminds them.
  final bool byPerson;

  /// The channel's own time and the later reminder the person asked for, when there are any.
  final DateTime? ownTime, remindAt;

  bool get waitsForPerson => byPerson && status == 'scheduled';
  bool get isLive => status == 'published';
  bool get isFailed => status == 'failed' && !triesAgain;

  factory Outlet.of(Json j) {
    final account = j['account'] as Json? ?? const {};
    final segments = (j['segments'] as List? ?? const []).cast<Json>(), own = _media(j['media']);
    DateTime? time(String key) => DateTime.tryParse(j[key] as String? ?? '')?.toLocal();
    return Outlet(
      id: j['id'] as String,
      channelId: j['social_account_id'] as String,
      platform: j['platform'] as String,
      name: account['display_name'] as String? ?? account['username'] as String? ?? '',
      avatar: account['avatar_url'] as String? ?? '',
      status: j['status'] as String? ?? 'draft',
      body: segments.isEmpty
          ? j['body'] as String? ?? ''
          : segments.map((s) => s['body'] as String? ?? '').where((s) => s.isNotEmpty).join('\n\n'),
      media: own.isNotEmpty ? own : segments.expand((s) => _media(s['media'])).toList(),
      link: j['external_url'] as String?,
      error: j['error_message'] as String?,
      errorKind: j['error_kind'] as String?,
      errorAction: j['error_action'] as String? ?? '',
      triesAgain: j['status'] == 'failed' && j['error_retryable'] == true,
      at: time('published_at'),
      settings: j['settings'] as Json? ?? const {},
      format: j['output_profile'] as String? ?? '',
      byPerson: j['delivery_mode'] == 'reminder',
      ownTime: time('schedule_override'),
      remindAt: time('remind_at'),
    );
  }
}

class Post {
  const Post({
    required this.id,
    required this.revision,
    required this.status,
    required this.text,
    required this.title,
    required this.plannedAt,
    required this.ranAt,
    required this.updatedAt,
    required this.media,
    required this.outlets,
    required this.source,
    required this.dismissed,
    required this.reviewState,
    this.authorId = '',
  });

  final String id, status, text, title, source, authorId;
  final int revision;
  final DateTime? plannedAt, ranAt;
  final DateTime updatedAt;
  final List<Media> media;
  final List<Outlet> outlets;
  final bool dismissed;
  final String? reviewState;

  /// Where it stands in the calendar: planned posts by their plan, sent ones by the real time.
  DateTime? get at => state == PostState.planned ? plannedAt : ranAt ?? plannedAt;

  PostState get state {
    if (status == 'publishing') return PostState.sending;
    final failed = outlets.where((o) => o.isFailed).length,
        live = outlets.where((o) => o.isLive).length;
    if (failed > 0) return live > 0 ? PostState.partly : PostState.failed;
    if (triesAgain) return PostState.sending;
    return switch (status) {
      'published' => PostState.live,
      'failed' => PostState.failed,
      'scheduled' => PostState.planned,
      _ => PostState.draft,
    };
  }

  /// A channel did not take it yet and PostMovo goes on trying.
  bool get triesAgain => outlets.any((o) => o.triesAgain);

  /// PostMovo sends it to at least one channel by itself.
  bool get goesOut => outlets.any((o) => !o.byPerson);

  /// What the person still posts themselves.
  Iterable<Outlet> get turns => outlets.where((o) => o.waitsForPerson);

  /// When a channel goes out, or when the person is reminded of it.
  DateTime? timeOf(Outlet o) {
    final planned = o.ownTime ?? plannedAt, later = o.remindAt;
    return later != null && (planned == null || later.isAfter(planned)) ? later : planned;
  }

  /// The first channel whose time has come and that waits for the person.
  Outlet? get due => turns
      .where((o) => !(o.ownTime ?? plannedAt ?? DateTime.now()).isAfter(DateTime.now()))
      .firstOrNull;

  List<String> get platforms => {for (final o in outlets) o.platform}.toList();
  Media? get cover => media.firstOrNull ?? outlets.expand((o) => o.media).firstOrNull;
  bool get byAssistant => source == 'mcp';

  factory Post.of(Json j) {
    final segments = (j['segments'] as List? ?? const []).cast<Json>();
    final outlets = [for (final r in j['renditions'] as List? ?? const []) Outlet.of(r as Json)];
    final text = segments
        .map((s) => s['body'] as String? ?? '')
        .where((s) => s.isNotEmpty)
        .join('\n\n');
    final own = _media(j['media']);
    return Post(
      id: j['id'] as String,
      revision: j['revision'] as int? ?? 0,
      status: j['status'] as String? ?? 'draft',
      text: [
        text,
        j['source_text'] as String? ?? '',
        ...outlets.map((o) => o.body),
        j['title'] as String? ?? '',
      ].firstWhere((s) => s.trim().isNotEmpty, orElse: () => ''),
      title: j['title'] as String? ?? '',
      plannedAt: DateTime.tryParse(j['scheduled_at'] as String? ?? '')?.toLocal(),
      ranAt: DateTime.tryParse(j['actual_run_at'] as String? ?? '')?.toLocal(),
      updatedAt: DateTime.tryParse(j['updated_at'] as String? ?? '')?.toLocal() ?? DateTime.now(),
      media: own.isNotEmpty ? own : segments.expand((s) => _media(s['media'])).toList(),
      outlets: outlets,
      source: j['creation_source'] as String? ?? 'web',
      dismissed: j['failure_dismissed_at'] != null,
      reviewState: j['review_state'] as String?,
      authorId: j['created_by'] as String? ?? '',
    );
  }
}

/// A free posting time and the channels that have it.
class Slot {
  const Slot(this.at, this.channelIds);

  final DateTime at;
  final List<String> channelIds;
}
