import 'dart:async';
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:video_player/video_player.dart';

import '../../core/api.dart';
import '../../core/session.dart';
import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import 'channel_settings.dart';
import 'compose_page.dart';
import 'composer.dart';

/// The film of a post: play it, choose the picture people see first, see where it is too long.
class VideoPage extends ConsumerStatefulWidget {
  const VideoPage(this.post, this.film, {super.key, required this.channels});

  final Composer post;
  final Attachment film;
  final List<Channel> channels;

  @override
  ConsumerState<VideoPage> createState() => _VideoPageState();
}

class _VideoPageState extends ConsumerState<VideoPage> {
  static const _count = 7;

  late Attachment _film = widget.film;
  VideoPlayerController? _player, _reader;
  final _plate = GlobalKey();
  var _frames = <ui.Image?>[];
  bool _broken = false;
  Timer? _settle;
  double? _drag;

  @override
  void initState() {
    super.initState();
    _open();
  }

  @override
  void dispose() {
    _settle?.cancel();
    _player?.dispose();
    _reader?.dispose();
    for (final f in _frames) {
      f?.dispose();
    }
    super.dispose();
  }

  VideoPlayerController _controller() {
    if (_film.file case final XFile file) return VideoPlayerController.file(File(file.path));
    final address = mediaUrl(_film.raw!['url'] as String? ?? '');
    return VideoPlayerController.networkUrl(
      Uri.parse(address),
      httpHeaders: mediaHeaders(address, ref.read(sessionProvider).token),
    );
  }

  Future<void> _open() async {
    final film = _film, player = _controller();
    _player = player;
    try {
      await player.initialize();
      if (!mounted || film != _film) return;
      await player.seekTo(Duration(milliseconds: film.cover ?? 0));
      if (!mounted || film != _film) return;
      setState(() => _frames = List.filled(_count, null));
      player.addListener(_tick);
      await _read(film);
    } on Object {
      if (mounted && film == _film) setState(() => _broken = true);
    }
  }

  void _tick() {
    if (mounted) setState(() {});
  }

  /// The strip shows the film itself, drawn by a second player nobody sees.
  Future<void> _read(Attachment film) async {
    final reader = _controller();
    _reader = reader;
    try {
      await reader.initialize();
      await reader.setVolume(0);
      if (!mounted || film != _film) return;
      setState(() {});
      final step = reader.value.duration.inMilliseconds ~/ _count;
      for (var i = 0; i < _count; i++) {
        await reader.seekTo(Duration(milliseconds: step * i + step ~/ 2));
        await Future<void>.delayed(const Duration(milliseconds: 220));
        if (!mounted || film != _film) return;
        final box = _plate.currentContext?.findRenderObject();
        if (box is! RenderRepaintBoundary || !box.hasSize) continue;
        final image = await box.toImage(pixelRatio: 2);
        if (!mounted || film != _film) return image.dispose();
        setState(() => _frames[i] = image);
      }
    } on Object {
      // The strip stays plain; the big picture still follows the finger.
    } finally {
      if (_reader == reader) _reader = null;
      if (mounted) setState(() {});
      await reader.dispose();
    }
  }

  int get _length => _player?.value.duration.inMilliseconds ?? 0;

  void _seek(double part) {
    final player = _player!, at = (part.clamp(0, 1) * _length).round();
    setState(() => _drag = part.clamp(0, 1));
    if (player.value.isPlaying) player.pause();
    player.seekTo(Duration(milliseconds: at.clamp(0, _length - 40)));
  }

  void _choose() {
    final part = _drag;
    if (part == null) return;
    HapticFeedback.selectionClick();
    setState(() => _drag = null);
    // The last picture of a film cannot be reached on every network.
    widget.post.coverFrame(
      _film,
      (part * _length).round().clamp(0, (_length - 100).clamp(0, _length)),
    );
  }

  Future<void> _photo() async {
    try {
      final file = await ImagePicker().pickImage(source: ImageSource.gallery);
      if (file != null && mounted) await widget.post.coverPhoto(_film, file);
    } on PlatformException {
      if (mounted) say(context, context.t.photosClosed, bad: true);
    }
  }

  Future<void> _other() async {
    try {
      final file = await ImagePicker().pickVideo(source: ImageSource.gallery);
      if (file == null || !mounted) return;
      final fresh = await widget.post.replace(_film, file), old = _player;
      if (!mounted) return;
      setState(() {
        _film = fresh;
        _player = null;
        _broken = false;
        _drag = null;
        _frames = [];
      });
      await old?.dispose();
      await _open();
    } on PlatformException {
      if (mounted) say(context, context.t.photosClosed, bad: true);
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.post,
    builder: (context, _) {
      final t = context.t, c = context.c, post = widget.post, player = _player;
      final ready = player != null && player.value.isInitialized;
      final channels = [
        for (final ch in widget.channels)
          if (post.channels.contains(ch.id)) ch,
      ];
      final fits = [
        for (final ch in channels)
          if (!_tooLong(ch)) ch,
      ];
      return PmPage(
        bar: NavBar(
          title: t.film,
          end: TextAction(t.done, style: Ty.bodyS, onTap: () => Navigator.of(context).pop()),
        ),
        foot: Row(
          spacing: 10,
          children: [
            Expanded(
              child: BigButton(t.otherFilm, kind: Kind.plain, onTap: _other),
            ),
            if (fits.isNotEmpty && fits.length < channels.length)
              Expanded(
                child: BigButton(
                  fits.length == 1 ? t.onlyOn(networkName(fits.first.platform)) : t.onlyWhereFits,
                  onTap: () {
                    post.channels.removeWhere((id) => fits.every((ch) => ch.id != id));
                    post.touch();
                  },
                ),
              ),
          ],
        ),
        show: ready,
        children: [
          SizedBox(
            height: (MediaQuery.sizeOf(context).height * .42).clamp(220, 420),
            child: Center(
              child: Swap(
                from: .94,
                child: _broken
                    ? Text(
                        t.filmBroken,
                        key: const ValueKey(0),
                        textAlign: TextAlign.center,
                        style: Ty.sub.on(c.ink3),
                      )
                    : !ready
                    ? const CircularProgressIndicator(key: ValueKey(1), strokeWidth: 2.5)
                    : KeyedSubtree(key: ObjectKey(player), child: _screen(player)),
              ),
            ),
          ),
          if (ready) ...[
            Row(
              children: [
                Expanded(child: Text(t.cover, style: Ty.head.on(c.ink))),
                TextAction(t.useAPhoto, onTap: _photo),
              ],
            ),
            if (_film.photo case final Attachment photo)
              Row(
                spacing: 12,
                children: [
                  Stack(
                    alignment: Alignment.center,
                    children: [
                      AttachmentCover(photo, size: 64, radius: 14),
                      if (photo.pending)
                        const SizedBox.square(
                          dimension: 22,
                          child: CircularProgressIndicator(strokeWidth: 2.5),
                        ),
                    ],
                  ),
                  Expanded(
                    child: Text(
                      photo.failed ? t.uploadFailed : t.coverIsPhoto,
                      style: Ty.sub.on(photo.failed ? c.bad : c.ink2),
                    ),
                  ),
                  SmallButton(
                    photo.failed ? t.tryAgain : t.useTheFilm,
                    onTap: () => photo.failed
                        ? post.upload(photo)
                        : post.coverFrame(_film, _film.cover ?? 0),
                  ),
                ],
              )
            else
              _strip(),
          ],
          if (channels.isNotEmpty)
            RowCard([for (final ch in channels) _row(ch)])
          else
            Text(t.needChannel, style: Ty.sub.on(c.ink3)),
          RowCard([
            PmRow(
              icon: 'eye',
              title: t.altTitle,
              sub: _film.alt.isEmpty ? null : _film.alt,
              onTap: () => describe(context, _film, post.touch),
            ),
          ]),
        ],
      );
    },
  );

  Widget _screen(VideoPlayerController player) {
    final playing = player.value.isPlaying, t = context.t;
    return AspectRatio(
      aspectRatio: player.value.aspectRatio,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(Radii.l),
        child: Press(
          label: playing ? t.pause : t.play,
          onTap: () {
            if (playing) {
              player.pause();
            } else {
              player.play();
            }
          },
          child: Stack(
            fit: StackFit.expand,
            children: [
              if (_reader case final VideoPlayerController reader when reader.value.isInitialized)
                RepaintBoundary(
                  key: _plate,
                  child: FittedBox(
                    fit: BoxFit.cover,
                    clipBehavior: Clip.hardEdge,
                    child: SizedBox.fromSize(size: reader.value.size, child: VideoPlayer(reader)),
                  ),
                ),
              VideoPlayer(player),
              Center(
                child: AnimatedOpacity(
                  opacity: playing ? 0 : 1,
                  duration: Motion.tab,
                  child: AnimatedScale(
                    scale: playing && !context.calm ? 1.4 : 1,
                    duration: const Duration(milliseconds: 260),
                    curve: Motion.settle,
                    child: Container(
                      width: 64,
                      height: 64,
                      alignment: Alignment.center,
                      decoration: const BoxDecoration(
                        shape: BoxShape.circle,
                        color: Color(0x8C120A26),
                      ),
                      child: const PmIcon('play', size: 28, color: Color(0xFFFFFFFF)),
                    ),
                  ),
                ),
              ),
              PositionedDirectional(
                end: 10,
                bottom: 10,
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
                  decoration: BoxDecoration(
                    color: const Color(0x99120A26),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Text(clock(_length), style: Ty.capS.on(const Color(0xFFFFFFFF))),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _strip() {
    final c = context.c, now = _drag ?? (_length == 0 ? 0.0 : (_film.cover ?? 0) / _length);
    return Semantics(
      slider: true,
      label: context.t.cover,
      value: clock((now * _length).round()),
      child: LayoutBuilder(
        builder: (context, box) {
          final wide = box.maxWidth, cell = wide / _count;
          return Directionality(
            textDirection: TextDirection.ltr,
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTapDown: (d) => _seek(d.localPosition.dx / wide),
              onTapUp: (_) => _choose(),
              onHorizontalDragUpdate: (d) => _seek(d.localPosition.dx / wide),
              onHorizontalDragEnd: (_) => _choose(),
              child: SizedBox(
                height: 72,
                child: Stack(
                  children: [
                    Positioned.fill(
                      top: 4,
                      bottom: 4,
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(12),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            for (final f in _frames)
                              Expanded(
                                child: f == null
                                    ? ColoredBox(color: c.fill)
                                    : RawImage(image: f, fit: BoxFit.cover),
                              ),
                          ],
                        ),
                      ),
                    ),
                    Positioned(
                      left: (now * wide - cell / 2).clamp(0, wide - cell),
                      width: cell,
                      top: 0,
                      bottom: 0,
                      child: DecoratedBox(
                        decoration: BoxDecoration(
                          borderRadius: BorderRadius.circular(14),
                          border: Border.all(color: c.brand, width: 3.5),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }

  int? _limit(Channel ch) {
    final most = (widget.post.fits[ch.id]?.raw['media'] as Json?)?['max_duration_seconds'] as num?;
    return most == null || most <= 0 ? null : most.round();
  }

  bool _tooLong(Channel ch) {
    final limit = _limit(ch),
        length = _length > 0 ? _length : (_film.raw?['duration_ms'] as int?) ?? 0;
    final said = widget.post.fits[ch.id]?.errors.any((i) => i['code'] == 'media_duration') ?? false;
    return said || (limit != null && length > limit * 1000 + 500);
  }

  Widget _row(Channel ch) {
    final t = context.t, c = context.c, fit = widget.post.fits[ch.id], limit = _limit(ch);
    final long = _tooLong(ch), over = limit == null ? 0 : ((_length - limit * 1000) / 1000).ceil();
    final values = widget.post.version(ch.id).settings;
    final settings =
        fit?.settings.where((s) => ChannelSettings.applies(s, fit, values)) ?? const [];
    final photo = settings.where((s) => coverPictures.contains(s['key'])).firstOrNull;
    final frame = settings.any((s) => s['control'] == 'cover_frame');
    final needsPhoto = photo?['required'] == true && values[photo!['key']] == null;
    return PmRow(
      lead: NetworkMark(ch.platform, size: 28),
      title: networkName(ch.platform),
      maxSub: 3,
      sub: fit == null
          ? null
          : [
              if (long)
                limit == null || over <= 0
                    ? t.filmTooLong
                    : t.secondsTooLong(over, clock(limit * 1000))
              else if (limit != null)
                t.upTo(clock(limit * 1000))
              else
                t.anyLength,
              if (needsPhoto)
                t.needsCoverPhoto
              else if (photo == null && !frame)
                t.picksItsCover
              else if (_film.photo != null && photo == null)
                t.frameOnly
              else if (_film.photo == null && _film.coverAt != null && !frame)
                t.photoOnly,
            ].join('\n'),
      subColor: long || needsPhoto ? c.bad : null,
      end: Swap(
        from: .4,
        child: fit == null
            ? const SizedBox.square(
                key: ValueKey(0),
                dimension: 18,
                child: CircularProgressIndicator(strokeWidth: 2),
              )
            : PmIcon(
                long || needsPhoto ? 'triangle-alert' : 'circle-check',
                key: ValueKey(long || needsPhoto),
                size: 20,
                color: long || needsPhoto ? c.bad : c.ok,
              ),
      ),
    );
  }
}

String clock(int milliseconds) {
  final s = (milliseconds / 1000).round(), h = s ~/ 3600, m = s ~/ 60 % 60;
  final tail = '${s % 60}'.padLeft(2, '0');
  return h > 0 ? '$h:${'$m'.padLeft(2, '0')}:$tail' : '$m:$tail';
}
