import 'dart:convert';
import 'dart:io';

import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:crypto/crypto.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

import 'api.dart';

/// Whether the phone has no connection at all. Everything loads anew once it is back.
class Offline extends Notifier<bool> {
  @override
  bool build() {
    final all = Connectivity();
    final listening = all.onConnectivityChanged.listen(_set);
    all.checkConnectivity().then(_set);
    ref.onDispose(listening.cancel);
    return false;
  }

  void _set(List<ConnectivityResult> ways) {
    final off = ways.every((w) => w == ConnectivityResult.none);
    if (off == state) return;
    state = off;
    if (!off) ref.invalidate(apiProvider);
  }
}

final offlineProvider = NotifierProvider<Offline, bool>(Offline.new);

/// The last answer to every question, for times without a connection. It lies in the phone's cache
/// folder, which no backup takes along, and is emptied when the account leaves the phone.
abstract final class Shelf {
  static Future<Directory>? _open;

  static Future<Directory> _folder() => _open ??= () async {
    final folder = Directory('${(await getApplicationCacheDirectory()).path}/answers');
    await folder.create(recursive: true);
    final old = DateTime.now().subtract(const Duration(days: 14));
    await for (final file in folder.list()) {
      if ((await file.stat()).modified.isBefore(old)) await file.delete();
    }
    return folder;
  }();

  static Future<File> _file(String question) async =>
      File('${(await _folder()).path}/${sha1.convert(utf8.encode(question))}');

  static Future<void> keep(String question, Object? answer) async {
    try {
      await (await _file(question)).writeAsString(jsonEncode(answer));
    } on IOException {
      // A full phone still shows what it just loaded.
    }
  }

  static Future<Object?> find(String question) async {
    try {
      return jsonDecode(await (await _file(question)).readAsString());
    } on Exception {
      return null;
    }
  }

  static Future<void> clear() async {
    final folder = await _folder();
    _open = null;
    try {
      await folder.delete(recursive: true);
    } on IOException {
      // Already gone.
    }
  }
}
