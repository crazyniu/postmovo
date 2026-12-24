import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/core/session.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  test('signing out forgets the account on this phone', () async {
    final folder = await Directory.systemTemp.createTemp('session');
    addTearDown(() => folder.delete(recursive: true));
    TestWidgetsFlutterBinding.ensureInitialized().defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('plugins.flutter.io/path_provider'),
      (_) async => folder.path,
    );
    FlutterSecureStorage.setMockInitialValues({'session_token': 'token'});
    SharedPreferences.setMockInitialValues({'workspace_id': 'w1'});
    final container = ProviderContainer();
    addTearDown(container.dispose);
    container.listen(apiProvider, (_, _) {});
    await pumpEventQueue();
    expect(container.read(sessionProvider).state, SessionState.signedIn);
    expect(container.read(sessionProvider).workspaceId, 'w1');

    await container.read(sessionProvider.notifier).signOut();

    expect(container.read(sessionProvider).state, SessionState.signedOut);
    expect(await const FlutterSecureStorage().read(key: 'session_token'), isNull);
    expect((await SharedPreferences.getInstance()).getString('workspace_id'), isNull);
  });
}
