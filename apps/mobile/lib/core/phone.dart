import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

/// The two things the phone itself has to do: keep a file among the pictures, open another app.
abstract final class Phone {
  static const _channel = MethodChannel('postmovo/phone');

  /// False when the phone or the person does not allow it.
  static Future<bool> keep(String path, {required String name, required String mime}) async {
    try {
      final done = await _channel.invokeMethod<bool>('keep', {
        'path': path,
        'name': name,
        'mime': mime,
      });
      return done ?? false;
    } on PlatformException {
      return false;
    } on MissingPluginException {
      return false;
    }
  }

  /// Opens the network's app, or its page when the phone does not have the app.
  static Future<void> openNetwork(String platform) async {
    final (app, scheme, page) = _apps[platform] ?? (null, null, null);
    try {
      if (app != null &&
          await _channel.invokeMethod<bool>('open', {'app': app, 'scheme': scheme}) == true) {
        return;
      }
    } on PlatformException {
      // Then its page.
    } on MissingPluginException {
      // Then its page.
    }
    if (page != null) await launchUrl(Uri.parse(page), mode: LaunchMode.externalApplication);
  }

  /// Whether there is something to open for this network.
  static bool knows(String platform) => _apps.containsKey(platform);

  /// Android package, iPhone scheme, web page. The packages also stand in the Android manifest and
  /// the schemes in the iPhone's Info.plist, or the phone does not tell whether the app is there.
  static const _apps = {
    'instagram': ('com.instagram.android', 'instagram', 'https://www.instagram.com/'),
    'tiktok': ('com.zhiliaoapp.musically', 'snssdk1233', 'https://www.tiktok.com/upload'),
    'threads': ('com.instagram.barcelona', 'barcelona', 'https://www.threads.com/'),
    'facebook': ('com.facebook.katana', 'fb', 'https://www.facebook.com/'),
    'x': ('com.twitter.android', 'twitter', 'https://x.com/compose/post'),
    'youtube': ('com.google.android.youtube', 'youtube', 'https://studio.youtube.com/'),
    'linkedin': ('com.linkedin.android', 'linkedin', 'https://www.linkedin.com/feed/'),
    'pinterest': ('com.pinterest', 'pinterest', 'https://www.pinterest.com/'),
    'bluesky': ('xyz.blueskyweb.app', 'bluesky', 'https://bsky.app/'),
    'telegram': ('org.telegram.messenger', 'tg', 'https://web.telegram.org/'),
    'discord': ('com.discord', 'discord', 'https://discord.com/app'),
    'tumblr': ('com.tumblr', 'tumblr', 'https://www.tumblr.com/new'),
    'twitch': ('tv.twitch.android.app', 'twitch', 'https://www.twitch.tv/'),
    'mastodon': ('org.joinmastodon.android', 'mastodon', 'https://joinmastodon.org/apps'),
    'kick': ('com.kick.mobile', 'kick', 'https://kick.com/'),
    'dribbble': (null, null, 'https://dribbble.com/uploads/new'),
  };
}
