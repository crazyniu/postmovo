import 'package:material_ui/material_ui.dart';

import '../../models/people.dart';
import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';
import '../posts/post_card.dart';
import 'compose_page.dart';
import 'composer.dart';

/// The post as each network will show it; swipe from one to the next.
class PreviewPage extends StatefulWidget {
  const PreviewPage(this.post, this.channels, {super.key, this.first});

  final Composer post;
  final List<Channel> channels;
  final String? first;

  @override
  State<PreviewPage> createState() => _PreviewPageState();
}

class _PreviewPageState extends State<PreviewPage> {
  late int _at = widget.channels
      .indexWhere((ch) => ch.id == widget.first)
      .clamp(0, widget.channels.length - 1);
  late final _pages = PageController(initialPage: _at);

  @override
  void dispose() {
    _pages.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final channels = widget.channels;
    return Scaffold(
      appBar: NavBar(close: true, title: context.t.preview),
      body: Column(
        children: [
          SizedBox(
            height: 46,
            child: ListView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 4),
              children: [
                for (final (i, ch) in channels.indexed)
                  Padding(
                    padding: const EdgeInsetsDirectional.only(end: 8),
                    child: PmChip(
                      networkName(ch.platform),
                      on: i == _at,
                      mark: ch.platform,
                      iconOnly: i != _at,
                      onTap: () =>
                          _pages.animateToPage(i, duration: Motion.push, curve: Motion.glide),
                    ),
                  ),
              ],
            ),
          ),
          Expanded(
            child: Stage(
              child: PageView(
                controller: _pages,
                onPageChanged: (i) => setState(() => _at = i),
                children: [
                  for (final ch in channels)
                    ListView(
                      padding: EdgeInsets.fromLTRB(
                        20,
                        14,
                        20,
                        24 + MediaQuery.paddingOf(context).bottom,
                      ),
                      children: [
                        for (final part
                            in widget.post.threaded(ch.id) ? widget.post.parts : const [null])
                          Padding(
                            padding: EdgeInsets.only(
                              top: part == null || part == widget.post.first ? 0 : 10,
                            ),
                            child: Rise(
                              dy: 28,
                              from: .96,
                              child: _Look(post: widget.post, channel: ch, part: part),
                            ),
                          ),
                        const SizedBox(height: 18),
                        Text(
                          channels.length > 1
                              ? context.t.previewSwipe(
                                  channels
                                      .where((o) => o.id != ch.id)
                                      .map((o) => networkName(o.platform))
                                      .toSet()
                                      .join(', '),
                                )
                              : context.t.previewNote,
                          textAlign: TextAlign.center,
                          style: Ty.sub.on(context.c.ink3),
                        ),
                      ],
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Picture networks show the picture first, the others the text.
class _Look extends StatelessWidget {
  const _Look({required this.post, required this.channel, this.part});

  final Composer post;
  final Channel channel;

  /// One part of a thread; null shows the whole post.
  final Part? part;

  static const _pictureFirst = {'instagram', 'pinterest', 'pixelfed', 'dribbble'};
  static const _tall = {'tiktok', 'youtube'};

  @override
  Widget build(BuildContext context) {
    final c = context.c, text = (part?.text ?? post.textOf(channel.id)).trim();
    final media = part?.media ?? post.parts.expand((p) => p.media).toList(),
        format = post.fits[channel.id]?.format ?? '';
    final tall =
        media.isNotEmpty &&
        (_tall.contains(channel.platform) ||
            format.contains('reel') ||
            format.contains('story') ||
            format.contains('short'));
    final head = Padding(
      padding: const EdgeInsets.fromLTRB(12, 12, 12, 12),
      child: Row(
        spacing: 10,
        children: [
          Avatar(url: channel.avatar, name: channel.name, size: 34),
          Expanded(
            child: Text(
              channel.name,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: Ty.subS.on(c.ink),
            ),
          ),
          NetworkMark(channel.platform, size: 20),
        ],
      ),
    );
    if (tall) return _Tall(channel: channel, text: text, media: media);
    final pictures = media.isEmpty ? null : _Pictures(media);
    final words = Padding(
      padding: const EdgeInsets.fromLTRB(14, 10, 14, 14),
      child: _pictureFirst.contains(channel.platform)
          ? Text.rich(
              TextSpan(
                children: [
                  TextSpan(text: '${channel.name} ', style: Ty.subS),
                  _tagged(context, text),
                ],
              ),
              style: Ty.sub.on(c.ink),
            )
          : Text.rich(_tagged(context, text), style: Ty.body.on(c.ink)),
    );
    return Container(
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(Radii.l),
        boxShadow: c.dark ? null : Shadows.card,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: _pictureFirst.contains(channel.platform)
            ? [head, ?pictures, const _Acts(end: 4), words]
            : [head, if (text.isNotEmpty) words, ?pictures, const _Acts()],
      ),
    );
  }

  static InlineSpan _tagged(BuildContext context, String text) =>
      (TaggedText(text: text)).buildTextSpan(context: context, withComposing: false);
}

class _Acts extends StatelessWidget {
  const _Acts({this.end = 14});

  final double end;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.fromLTRB(14, 12, 14, end),
    child: const Row(
      spacing: 14,
      children: [
        Rise.pop(order: 4, child: PmIcon('heart', size: 24)),
        Rise.pop(order: 5, child: PmIcon('message-circle', size: 24)),
        Rise.pop(order: 6, child: PmIcon('send', size: 24)),
      ],
    ),
  );
}

class _Pictures extends StatefulWidget {
  const _Pictures(this.media);

  final List<Attachment> media;

  @override
  State<_Pictures> createState() => _PicturesState();
}

class _PicturesState extends State<_Pictures> {
  int _at = 0;

  @override
  Widget build(BuildContext context) => Column(
    children: [
      AspectRatio(
        aspectRatio: .8,
        child: PageView(
          onPageChanged: (i) => setState(() => _at = i),
          children: [for (final m in widget.media) AnyPicture(m)],
        ),
      ),
      if (widget.media.length > 1)
        Padding(
          padding: const EdgeInsets.only(top: 10),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            spacing: 6,
            children: [
              for (var i = 0; i < widget.media.length; i++)
                AnimatedContainer(
                  duration: Motion.tab,
                  width: 7,
                  height: 7,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: i == _at ? context.c.brand : context.c.line,
                  ),
                ),
            ],
          ),
        ),
    ],
  );
}

/// Full-screen formats: the picture fills the frame, the words lie on it.
class _Tall extends StatelessWidget {
  const _Tall({required this.channel, required this.text, required this.media});

  final Channel channel;
  final String text;
  final List<Attachment> media;

  @override
  Widget build(BuildContext context) {
    const white = Color(0xFFFFFFFF);
    return ClipRRect(
      borderRadius: BorderRadius.circular(Radii.l),
      child: AspectRatio(
        aspectRatio: 9 / 16,
        child: Stack(
          fit: StackFit.expand,
          children: [
            AnyPicture(media.first),
            const DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.center,
                  end: Alignment.bottomCenter,
                  colors: [Color(0x00000000), Color(0xB3000000)],
                ),
              ),
            ),
            const PositionedDirectional(
              end: 14,
              bottom: 90,
              child: Column(
                spacing: 20,
                children: [
                  Rise.pop(order: 4, child: PmIcon('heart', size: 28, color: white)),
                  Rise.pop(order: 5, child: PmIcon('message-circle', size: 28, color: white)),
                  Rise.pop(order: 6, child: PmIcon('share', size: 26, color: white)),
                ],
              ),
            ),
            PositionedDirectional(
              start: 16,
              end: 66,
              bottom: 20,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                spacing: 4,
                children: [
                  Text(
                    '@${channel.name}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Ty.bodyS.on(white),
                  ),
                  Text(text, maxLines: 3, overflow: TextOverflow.ellipsis, style: Ty.sub.on(white)),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// A picture from the server, or from the phone while it is still going up.
class AnyPicture extends StatelessWidget {
  const AnyPicture(this.item, {super.key});

  final Attachment item;

  @override
  Widget build(BuildContext context) => switch (item) {
    Attachment(photo: final photo?) => AnyPicture(photo),
    Attachment(media: final media?) => LayoutBuilder(
      builder: (_, box) =>
          media.isVideo ? Cover(media, size: box.maxWidth, radius: 0) : Picture(media.thumb),
    ),
    Attachment(isVideo: true) => FilmStill(item.file!, at: item.cover ?? 0),
    _ => LocalPicture(item.file!),
  };
}
