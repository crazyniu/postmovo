import 'package:flutter/services.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';

import 'api.dart';

/// Google or Apple in the browser. The way back carries a code that only this app can use: the
/// server wants the `binding` with it, and that never left the app. Null when the page was closed.
///
/// With an [action] it proves who is there for that one action instead of signing in.
Future<Json?> browserSignIn(Api api, String provider, {String? action, bool signup = false}) async {
  final start = action == null
      ? await api.post('/auth/oidc/$provider/app-start', {'signup': signup})
      : await api.post('/auth/oidc/$provider/app-reauth', {'action': action});
  final String back;
  try {
    back = await FlutterWebAuth2.authenticate(
      url: start['authorization_url'] as String,
      callbackUrlScheme: 'postmovo',
    );
  } on PlatformException {
    return null;
  }
  final way = Uri.parse(back).queryParameters;
  if (way['error'] == 'access_denied') return null;
  if (way['code'] == null) throw const ApiError(Trouble.server);
  return api.post('/auth/oidc/$provider/app-complete', {
    'code': way['code'],
    'state': way['state'] ?? '',
    'binding': start['binding'],
  });
}
