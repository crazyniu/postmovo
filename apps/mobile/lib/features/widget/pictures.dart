import 'dart:async';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui';

import 'package:dio/dio.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:path_provider/path_provider.dart';

import '../../core/api.dart';
import '../../models/post.dart';

/// A small copy of a cover, for places outside the app. Null when there is none to be had.
Future<Uint8List?> coverBytes(Api api, Media media) async {
  if (media.isVideo && media.thumb == media.url) return null;
  try {
    final answer = await Dio().get<List<int>>(
      media.thumb,
      options: Options(
        responseType: ResponseType.bytes,
        receiveTimeout: const Duration(seconds: 20),
        headers: mediaHeaders(
          media.thumb,
          (api.dio.options.headers['Authorization'] as String?)?.replaceFirst('Bearer ', ''),
        ),
      ),
    );
    final codec = await instantiateImageCodec(
      Uint8List.fromList(answer.data!),
      targetWidth: 320,
    ).timeout(const Duration(seconds: 8));
    return await _png((await codec.getNextFrame()).image);
  } on Exception {
    return null;
  }
}

/// The same as a file in the cache, made once.
Future<String?> coverFile(Api api, Media media) async {
  final folder = Directory('${(await getApplicationCacheDirectory()).path}/covers');
  final file = File('${folder.path}/${media.id}.png');
  if (await file.exists()) return file.path;
  final bytes = await coverBytes(api, media);
  if (bytes == null) return null;
  try {
    await folder.create(recursive: true);
    await file.writeAsBytes(bytes);
    return file.path;
  } on IOException {
    return null;
  }
}

Future<void> dropCovers() async {
  final folder = Directory('${(await getApplicationCacheDirectory()).path}/covers');
  if (await folder.exists()) await folder.delete(recursive: true);
}

/// The mark of a network as a picture.
Future<Uint8List?> markBytes(String platform) async {
  try {
    final drawn = await vg.loadPicture(SvgAssetLoader('assets/networks/$platform.svg'), null);
    const side = 72.0;
    final recorder = PictureRecorder();
    Canvas(recorder)
      ..scale(side / drawn.size.width, side / drawn.size.height)
      ..drawPicture(drawn.picture);
    // Without a screen, as after a push, the phone may never finish drawing.
    final image = await recorder
        .endRecording()
        .toImage(side.toInt(), side.toInt())
        .timeout(const Duration(seconds: 4));
    return await _png(image);
  } catch (_) {
    return null;
  }
}

Future<Uint8List?> _png(Image image) async =>
    (await image.toByteData(format: ImageByteFormat.png))?.buffer.asUint8List();
