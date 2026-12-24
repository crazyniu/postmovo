import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart' show XFile;
import 'package:path_provider/path_provider.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/offline.dart';
import '../../core/session.dart';
import '../ideas/kept_idea.dart';
import '../posts/posts_data.dart';
import 'composer.dart';

/// A post or an idea the phone holds because the server does not have all of it yet.
class Kept {
  Kept(this.key, this.raw, this.folder);

  final String key;

  /// Where its pictures lie. The system may move the app's storage, so it is never written down.
  final String folder;
  final Json raw;

  bool get isIdea => raw['kind'] == 'idea';
  String get workspaceId => raw['workspace_id'] as String;
  Json? get saved => raw['saved'] as Json?;
  String? get id => saved?['id'] as String?;
  DateTime get changedAt => DateTime.parse(raw['changed_at'] as String).toLocal();
  bool get dirty => raw['dirty'] != false;

  /// What the server had when both sides had changed.
  Json? get theirs => raw['theirs'] as Json?;

  /// The person pressed Schedule or Post now without a connection.
  Wish? get wish => raw['wish'] == null ? null : Wish.of(raw['wish'] as Json);

  /// The time that passed before the phone was online again.
  DateTime? get late => DateTime.tryParse(raw['late'] as String? ?? '')?.toLocal();

  /// Why the server did not take it, in its own words. Empty when it gave none.
  String? get refused => raw['refused'] as String?;

  bool get planned => saved?['status'] == 'scheduled';

  /// Changes to a planned post wait for its Save key, wherever the app was closed.
  bool get unsent => planned && wish == null && dirty;
  bool get asks => theirs != null || late != null || refused != null;

  String get text => isIdea
      ? [raw['title'], raw['body']].where((s) => s != null && s != '').join('\n')
      : [for (final p in raw['parts'] as List? ?? const []) (p as Json)['text'] as String]
            .where((s) => s.trim().isNotEmpty)
            .join('\n\n');
  List<String> get channels => (raw['channels'] as List? ?? const []).cast<String>();
}

class Wish {
  const Wish({this.at, required this.pressed});

  factory Wish.of(Json j) => Wish(
    at: DateTime.tryParse(j['at'] as String? ?? '')?.toLocal(),
    pressed: DateTime.parse(j['pressed'] as String).toLocal(),
  );

  /// Null means right away.
  final DateTime? at;
  final DateTime pressed;

  /// "Now" does not mean this evening: after ten minutes the person is asked again.
  bool get passed => at == null
      ? DateTime.now().difference(pressed) > const Duration(minutes: 10)
      : !at!.isAfter(DateTime.now());

  Json get json => {'at': at?.iso, 'pressed': pressed.iso};
}

/// Holds unsent writing in the phone's own storage and brings it to the server when it can.
/// Every account has its own folder: nobody else who signs in here sees or sends it.
class Outbox extends Notifier<List<Kept>> with WidgetsBindingObserver {
  final _open = <String>{};

  /// What new drafts became, for a list that still shows the old name.
  final sent = <String, String>{};
  (String, Completer<void>)? _now;
  final _writes = <String, Future<void>>{};
  Future<Directory>? _home;
  String _path = '';
  Completer<void> _ready = Completer();
  Timer? _again;
  bool _running = false, _alive = true;

  /// Once this is done, [state] holds what the phone has.
  Future<void> get ready => _ready.future;

  @override
  List<Kept> build() {
    _alive = true;
    final token = ref.watch(sessionProvider.select((s) => s.token));
    _ready = Completer();
    _home = null;
    ref.listen(offlineProvider, (_, off) {
      if (!off) unawaited(send());
    });
    WidgetsBinding.instance.addObserver(this);
    ref.onDispose(() {
      _alive = false;
      _again?.cancel();
      WidgetsBinding.instance.removeObserver(this);
    });
    if (token != null) unawaited(_read(_ready));
    return const [];
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) unawaited(send());
  }

  static String newKey() =>
      'new-${DateTime.now().millisecondsSinceEpoch.toRadixString(36)}${Random().nextInt(1 << 30).toRadixString(36)}';

  Future<Directory> _folder() => _home ??= () async {
    final me = await ref.read(meProvider.future);
    final folder = Directory('${(await getApplicationSupportDirectory()).path}/kept/${me.id}');
    _path = folder.path;
    return folder.create(recursive: true);
  }();

  Future<void> _read(Completer<void> done) async {
    try {
      final found = <Kept>[];
      await for (final entry in (await _folder()).list()) {
        if (entry is! Directory) continue;
        final file = File('${entry.path}/kept.json'), key = entry.path.split('/').last;
        if (_open.contains(key)) continue;
        if (!await file.exists()) {
          // Pictures of something the server has by now.
          await entry.delete(recursive: true);
          continue;
        }
        try {
          found.add(Kept(key, jsonDecode(await file.readAsString()) as Json, entry.path));
        } on FormatException {
          // Never written to its end; the state before it is with the server or gone.
        }
      }
      if (!_alive || done.isCompleted) return;
      _show([...state, ...found.where((k) => state.every((s) => s.key != k.key))]);
    } on Object {
      // Without the account there is no folder to look into; the next start tries again.
    }
    if (!done.isCompleted) done.complete();
    unawaited(send());
  }

  void _show(List<Kept> all) => state = all..sort((a, b) => b.changedAt.compareTo(a.changedAt));

  Kept? find(String idOrKey) => state.where((k) => k.key == idOrKey || k.id == idOrKey).firstOrNull;

  Future<Directory> place(String key) async =>
      Directory('${(await _folder()).path}/$key').create(recursive: true);

  /// Writes one after the other, so that an older state never lands on a newer one.
  Future<void> _after(String key, Future<void> Function() act) {
    final next = (_writes[key] ?? Future.value()).then((_) => act()).catchError((Object _) {});
    _writes[key] = next;
    return next;
  }

  Future<void> put(String key, Json raw) {
    final kept = Kept(key, {
      ...raw,
      'changed_at': raw['changed_at'] ?? DateTime.now().iso,
    }, '$_path/$key');
    _show([...state.where((k) => k.key != key), kept]);
    return _after(key, () async {
      final folder = await place(key), file = File('${folder.path}/kept.json.new');
      await file.writeAsString(jsonEncode(kept.raw), flush: true);
      await file.rename('${folder.path}/kept.json');
    });
  }

  /// Takes a picked picture out of the cache, which the system may empty at any time.
  Future<XFile> take(String key, XFile file) async {
    final folder = await place(key), dot = file.name.lastIndexOf('.');
    final to =
        '${folder.path}/${DateTime.now().microsecondsSinceEpoch}${dot < 0 ? '' : file.name.substring(dot)}';
    try {
      await File(file.path).rename(to);
    } on FileSystemException {
      await File(file.path).copy(to);
    }
    return XFile(to, name: file.name, mimeType: file.mimeType);
  }

  /// The server has it, or the person threw it away. The pictures stay while a page shows them.
  Future<void> drop(String key) {
    if (state.any((k) => k.key == key)) _show(state.where((k) => k.key != key).toList());
    return _after(key, () async {
      final folder = Directory('${(await _folder()).path}/$key');
      if (!await folder.exists()) return;
      if (!_open.contains(key)) {
        await folder.delete(recursive: true);
        return;
      }
      final file = File('${folder.path}/kept.json');
      if (await file.exists()) await file.delete();
    });
  }

  /// A page works on it: nothing is sent behind its back.
  void open(String key) => _open.add(key);

  /// Gives what waits under this name to a page, after a delivery that is just running.
  Future<Kept?> lend(String idOrKey) async {
    await ready;
    while (true) {
      final kept = find(idOrKey);
      if (kept == null) return null;
      final running = _now;
      if (running?.$1 != kept.key) {
        open(kept.key);
        return kept;
      }
      await running!.$2.future;
    }
  }

  Future<void> close(String key) async {
    _open.remove(key);
    if (state.every((k) => k.key != key)) await drop(key);
    await send();
  }

  /// Brings what waits to the server. What needs a decision stays until the person made it.
  Future<void> send() async {
    if (_running || !_alive || !_ready.isCompleted) return;
    _again?.cancel();
    _running = true;
    var changed = false, waiting = false;
    try {
      for (final kept in [...state]) {
        if (_open.contains(kept.key) || kept.unsent || kept.asks || !_alive) continue;
        if (ref.read(offlineProvider)) {
          waiting = true;
          break;
        }
        _open.add(kept.key);
        _now = (kept.key, Completer());
        try {
          final api = ref.read(apiProvider);
          final bool done;
          if (kept.isIdea) {
            done = await KeptIdea.of(kept).send(api, this);
          } else {
            final post = Composer.kept(api, kept, this);
            done = await post.deliver();
            if (post.id case final String id) sent[kept.key] = id;
          }
          done ? changed = true : waiting = true;
        } on Object {
          waiting = true;
        } finally {
          _open.remove(kept.key);
          _now?.$2.complete();
          _now = null;
          if (_alive && state.every((k) => k.key != kept.key)) await drop(kept.key);
        }
      }
    } finally {
      _running = false;
    }
    if (!_alive) return;
    if (changed) {
      postsChanged(ref);
      ref.invalidate(ideasProvider);
    }
    if (waiting) _again = Timer(const Duration(seconds: 40), () => unawaited(send()));
  }
}

final outboxProvider = NotifierProvider<Outbox, List<Kept>>(Outbox.new);

/// What waits in the workspace on screen.
final keptHereProvider = Provider<List<Kept>>((ref) {
  final workspace = ref.watch(workspaceProvider).value;
  return [
    for (final kept in ref.watch(outboxProvider))
      if (kept.workspaceId == workspace?.id) kept,
  ];
});
