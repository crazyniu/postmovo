import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';

import '../features/compose/compose_page.dart';
import '../ui/motion.dart' show curtainUp;
import 'router.dart';
import 'session.dart';

/// Ways into the app from outside: a push, a reminder, the widget. A tap that starts the app waits
/// until the launch curtain goes up and someone is signed in.
class Doors extends Notifier<void> {
  String? _path;
  var _last = ('', DateTime(0));

  static final _known = RegExp(
    r'^/(post|ready|community|channels)/[\w%.-]+(/sign-in)?(\?.*)?$'
    r'|^/(posts|ideas|community|insights|compose|ideas/new|approvals|notifications|channels)(\?.*)?$',
  );
  static const _tabs = {'/posts', '/ideas', '/community', '/insights'};

  @override
  void build() {
    curtainUp.addListener(_go);
    ref
      ..onDispose(() => curtainUp.removeListener(_go))
      ..listen(sessionProvider.select((s) => s.state), (_, _) => _go());
  }

  Future<void> open(String? path, {String? workspaceId}) async {
    if (path == null || !_known.hasMatch(path)) return;
    // Android had put the app to sleep: the tap that wakes it is reported twice.
    final now = DateTime.now();
    if (path == _last.$1 && now.difference(_last.$2) < const Duration(seconds: 5)) return;
    _last = (path, now);
    _path = path;
    if (workspaceId != null && workspaceId.isNotEmpty) {
      while (ref.read(sessionProvider).state == SessionState.starting) {
        await Future<void>.delayed(const Duration(milliseconds: 40));
      }
      await ref.read(sessionProvider.notifier).useWorkspace(workspaceId);
    }
    await _go();
  }

  Future<void> _go() async {
    if (!curtainUp.value || ref.read(sessionProvider).state != SessionState.signedIn) {
      return;
    }
    final path = _path, router = ref.read(routerProvider);
    if (path == null) return;
    _path = null;
    // The router first leaves the launch page or the sign-in.
    for (var i = 0; i < 50; i++) {
      final at = router.routerDelegate.currentConfiguration.uri.path;
      if (at != '/launch' && !at.startsWith('/welcome')) break;
      await Future<void>.delayed(const Duration(milliseconds: 40));
    }
    if (path == '/compose?from=photos') {
      final files = await ImagePicker().pickMultipleMedia();
      if (files.isNotEmpty) await router.push('/compose', extra: ComposeStart(files: files));
    } else if (_tabs.contains(path)) {
      router.go(path);
    } else {
      await router.push(path);
    }
  }
}

final doorsProvider = NotifierProvider<Doors, void>(Doors.new);
