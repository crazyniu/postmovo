import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_timezone/flutter_timezone.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../models/people.dart';
import 'api.dart';
import 'offline.dart';

enum SessionState { starting, signedOut, signedIn }

class Session {
  const Session(this.state, {this.token, this.workspaceId});

  final SessionState state;
  final String? token;
  final String? workspaceId;
}

/// The token stays in the phone's key store. The chosen workspace is no secret.
class SessionNotifier extends Notifier<Session> {
  static const _vault = FlutterSecureStorage();
  static const _tokenKey = 'session_token', _workspaceKey = 'workspace_id';

  @override
  Session build() {
    _start();
    return const Session(SessionState.starting);
  }

  Future<void> _start() async {
    String? token;
    try {
      token = await _vault.read(key: _tokenKey);
    } catch (_) {
      // A key store that lost its key (restored backup) cannot be read again.
      await _vault.deleteAll();
    }
    final saved = await SharedPreferences.getInstance();
    state = token == null
        ? const Session(SessionState.signedOut)
        : Session(SessionState.signedIn, token: token, workspaceId: saved.getString(_workspaceKey));
  }

  Future<void> signIn(String token) async {
    await _vault.write(key: _tokenKey, value: token);
    state = Session(SessionState.signedIn, token: token);
  }

  Future<void> useWorkspace(String id) async {
    if (state.workspaceId == id) return;
    (await SharedPreferences.getInstance()).setString(_workspaceKey, id);
    state = Session(state.state, token: state.token, workspaceId: id);
  }

  /// Ends the session here at once, and on the server as soon as it answers.
  Future<void> signOut() async {
    // Not the shared one: it depends on this session.
    final last = Api(token: state.token, onSignedOut: () {});
    unawaited(last.post('/auth/logout').then<void>((_) {}, onError: (_) {}));
    await drop();
  }

  Future<void> drop() async {
    await _vault.delete(key: _tokenKey);
    await Shelf.clear();
    (await SharedPreferences.getInstance()).remove(_workspaceKey);
    state = const Session(SessionState.signedOut);
  }
}

final sessionProvider = NotifierProvider<SessionNotifier, Session>(SessionNotifier.new);

final meProvider = FutureProvider<Person>(
  (ref) async => Person.of(await ref.watch(apiProvider).get('/auth/me')),
);

final workspacesProvider = FutureProvider<List<Workspace>>(
  (ref) async => (await ref.watch(apiProvider).list('/workspaces')).map(Workspace.of).toList(),
);

/// Turns true once when a new account gets its first workspace: then the first steps open.
class Fresh extends Notifier<bool> {
  @override
  bool build() => false;
  void set(bool fresh) => state = fresh;
}

final freshProvider = NotifierProvider<Fresh, bool>(Fresh.new);

/// Approvers and viewers read the plan, but write nothing.
final canWriteProvider = Provider<bool>(
  (ref) => ref.watch(workspaceProvider).value?.canEdit ?? true,
);

/// The workspace on screen: the one used last, or the first. A new account has none yet.
final workspaceProvider = FutureProvider<Workspace>((ref) async {
  var all = await ref.watch(workspacesProvider.future);
  if (all.isEmpty) {
    final api = ref.watch(apiProvider), me = await ref.watch(meProvider.future);
    // Asked afresh, so that nobody gets a second one.
    if ((await api.list('/workspaces')).isEmpty) {
      final made = await api.post('/workspaces', {
        'name': me.name.contains('@') || me.name.isEmpty ? me.email.split('@').first : me.name,
      });
      try {
        final zone = await FlutterTimezone.getLocalTimezone();
        await api.patch('/workspaces/${made['id']}/settings', {'timezone': zone.identifier});
      } on Exception {
        // The settings on the web change the time zone too.
      }
      ref.read(freshProvider.notifier).set(true);
    }
    ref.invalidate(workspacesProvider);
    all = (await api.list('/workspaces')).map(Workspace.of).toList();
  }
  final chosen = ref.watch(sessionProvider.select((s) => s.workspaceId));
  if (all.isEmpty) throw const ApiError(Trouble.gone);
  return all.firstWhere((w) => w.id == chosen, orElse: () => all.first);
});
