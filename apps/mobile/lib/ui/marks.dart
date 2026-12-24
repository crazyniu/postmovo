import 'dart:io';

import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:image_picker/image_picker.dart' show XFile;
import 'package:material_ui/material_ui.dart';

import '../core/api.dart';
import '../core/session.dart';
import 'tokens.dart';

class PmIcon extends StatelessWidget {
  const PmIcon(this.name, {super.key, this.size = 24, this.color, this.flip = false});

  final String name;
  final double size;
  final Color? color;

  /// Arrows turn around where people read from right to left.
  final bool flip;

  @override
  Widget build(BuildContext context) => SvgPicture.asset(
    'assets/icons/$name.svg',
    width: size,
    height: size,
    matchTextDirection: flip,
    colorFilter: ColorFilter.mode(color ?? context.c.ink, BlendMode.srcIn),
  );
}

/// The square mark of a network.
class NetworkMark extends StatelessWidget {
  const NetworkMark(this.platform, {super.key, this.size = 22});

  final String platform;
  final double size;

  static const _drawn = {
    'instagram',
    'youtube',
    'x',
    'tiktok',
    'linkedin',
    'facebook',
    'threads',
    'bluesky',
    'pinterest',
    'mastodon',
    'telegram',
    'discord',
    'tumblr',
    'twitch',
    'kick',
    'dribbble',
    'pixelfed',
    'wordpress',
    'devto', 'hashnode', 'lemmy', 'nostr', 'whop', 'peertube', 'piefed', 'listmonk', 'slack', //
  };

  @override
  Widget build(BuildContext context) => _drawn.contains(platform)
      ? SvgPicture.asset('assets/networks/$platform.svg', width: size, height: size)
      : Container(
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: context.c.solid,
            borderRadius: BorderRadius.circular(size * .3),
          ),
          child: Text(
            platform.isEmpty ? '' : platform[0].toUpperCase(),
            style: Ty.capS.copyWith(color: context.c.onSolid, fontSize: size * .5, height: 1),
          ),
        );
}

class NetworkRow extends StatelessWidget {
  const NetworkRow(this.platforms, {super.key, this.size = 22});

  final List<String> platforms;
  final double size;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: size * .18,
    runSpacing: 4,
    children: [for (final p in platforms) NetworkMark(p, size: size)],
  );
}

/// A picture from the server or the web, with the sign-in only where it belongs.
class Picture extends ConsumerWidget {
  const Picture(this.url, {super.key, this.width, this.height, this.radius = 0, this.fallback});

  final String url;
  final double? width, height;
  final double radius;
  final Widget? fallback;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final token = ref.watch(sessionProvider.select((s) => s.token));
    final address = mediaUrl(url);
    final empty = fallback ?? ColoredBox(color: context.c.fill);
    final scale = MediaQuery.devicePixelRatioOf(context);
    return ClipRRect(
      borderRadius: BorderRadius.circular(radius),
      child: SizedBox(
        width: width,
        height: height,
        child: address.isEmpty
            ? empty
            : CachedNetworkImage(
                imageUrl: address,
                httpHeaders: mediaHeaders(address, token),
                fit: BoxFit.cover,
                memCacheWidth: width == null || width == double.infinity
                    ? 1080
                    : (width! * scale * 1.5).round(),
                fadeInDuration: Motion.tab,
                placeholder: (_, _) => ColoredBox(color: context.c.fill),
                errorWidget: (_, _, _) => empty,
              ),
      ),
    );
  }
}

/// A round picture of an account, with the mark of its network.
class Avatar extends StatelessWidget {
  const Avatar({
    super.key,
    required this.url,
    required this.name,
    this.platform,
    this.size = 40,
    this.ring,
  });

  final String url, name;
  final String? platform;
  final double size;
  final Color? ring;

  @override
  Widget build(BuildContext context) {
    final c = context.c;
    final badge = (size * .46).roundToDouble();
    final letters = name.replaceAll('@', '').trim();
    final face = Picture(
      url,
      width: size,
      height: size,
      radius: size / 2,
      fallback: Container(
        color: c.soft,
        alignment: Alignment.center,
        child: Text(
          letters.isEmpty
              ? ''
              : letters.characters.take(size < 32 ? 1 : 2).toString().toUpperCase(),
          style: Ty.subS.copyWith(color: c.brandText, fontSize: size * .32, height: 1),
        ),
      ),
    );
    if (platform == null) return face;
    return SizedBox(
      width: size + 3,
      height: size + 3,
      child: Stack(
        clipBehavior: Clip.none,
        children: [
          face,
          PositionedDirectional(
            end: -1,
            bottom: -1,
            child: Container(
              padding: const EdgeInsets.all(2),
              decoration: BoxDecoration(
                color: ring ?? c.card,
                borderRadius: BorderRadius.circular((badge + 4) * .36),
              ),
              child: NetworkMark(platform!, size: badge),
            ),
          ),
        ],
      ),
    );
  }
}

/// An icon on a tinted square, the lead of most rows.
class IconTile extends StatelessWidget {
  const IconTile(this.icon, {super.key, this.color, this.ground, this.size = 38});

  final String icon;
  final Color? color, ground;
  final double size;

  @override
  Widget build(BuildContext context) => Container(
    width: size,
    height: size,
    alignment: Alignment.center,
    decoration: BoxDecoration(
      color: ground ?? context.c.soft,
      borderRadius: BorderRadius.circular(size * .32),
    ),
    child: PmIcon(icon, size: size * .5, color: color ?? context.c.brandText),
  );
}

/// Names are the networks' own and stay the same in every language.
String networkName(String platform) => switch (platform) {
  'x' => 'X',
  'tiktok' => 'TikTok',
  'youtube' => 'YouTube',
  'linkedin' => 'LinkedIn',
  'googlebusiness' => 'Google Business',
  'wordpress' => 'WordPress',
  'devto' => 'DEV',
  'peertube' => 'PeerTube',
  'piefed' => 'PieFed',
  '' => '',
  _ => platform[0].toUpperCase() + platform.substring(1),
};

/// A picture of this phone that has not reached the server yet.
class LocalPicture extends StatelessWidget {
  const LocalPicture(this.file, {super.key, this.size});

  final XFile file;
  final double? size;

  @override
  Widget build(BuildContext context) => Image.file(
    File(file.path),
    width: size,
    height: size,
    fit: BoxFit.cover,
    cacheWidth: ((size ?? 400) * MediaQuery.devicePixelRatioOf(context) * 1.3).round(),
    errorBuilder: (_, _, _) => ColoredBox(color: context.c.fill),
  );
}
