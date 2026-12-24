import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../models/people.dart';
import 'api.dart';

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

  /// Ends the session here and on the server.
  Future<void> signOut() async {
    try {
      await ref.read(apiProvider).post('/auth/logout');
    } on ApiError {
      // Without a connection the phone still forgets the account.
    }
    await drop();
  }

  Future<void> drop() async {
    await _vault.delete(key: _tokenKey);
    (await SharedPreferences.getInstance()).remove(_workspaceKey);
    state = const Session(SessionState.signedOut);
  }
}

final sessionProvider = NotifierProvider<SessionNotifier, Session>(SessionNotifier.new);

final meProvider = FutureProvider<Person>((ref) async => Person.of(await ref.watch(apiProvider).get('/auth/me')));

final workspacesProvider = FutureProvider<List<Workspace>>(
  (ref) async => (await ref.watch(apiProvider).list('/workspaces')).map(Workspace.of).toList(),
);

/// The workspace on screen: the one used last, or the first.
final workspaceProvider = FutureProvider<Workspace>((ref) async {
  final all = await ref.watch(workspacesProvider.future);
  final chosen = ref.watch(sessionProvider.select((s) => s.workspaceId));
  if (all.isEmpty) throw const ApiError(Trouble.gone);
  return all.firstWhere((w) => w.id == chosen, orElse: () => all.first);
});
