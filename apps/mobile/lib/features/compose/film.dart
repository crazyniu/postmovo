import 'dart:io';

import 'package:flutter/services.dart';

/// Single pictures of a film, read by the phone itself.
/// A player's picture taken from the screen comes late and at times in wrong colours.
abstract final class Film {
  static const _phone = MethodChannel('postmovo/film');

  /// Null when the phone cannot read the film.
  static Future<Uint8List?> frame(
    Uri film, {
    required int at,
    int size = 480,
    Map<String, String> headers = const {},
  }) async {
    try {
      return await _phone.invokeMethod<Uint8List>('frame', {
        'film': film.isScheme('file') ? film.toFilePath() : '$film',
        'headers': headers,
        'at': at,
        'size': size,
      });
    } on PlatformException {
      return null;
    } on MissingPluginException {
      return null;
    }
  }

  static Uri of(String path) => File(path).absolute.uri;
}
