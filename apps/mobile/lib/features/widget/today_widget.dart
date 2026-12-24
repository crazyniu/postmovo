import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:home_widget/home_widget.dart';

import '../../core/api.dart';
import '../../core/days.dart';
import '../../core/push.dart';
import '../../core/session.dart';
import '../../core/settings.dart';
import '../../l10n/strings.dart';
import '../../models/post.dart';
import '../posts/posts_data.dart';
import 'pictures.dart';

/// The names the native widgets have, on both phones. The group is the iPhone's shared folder; it
/// stands in ios/PostMovoWidget too.
const _group = 'group.com.postmovo.app';
const _widgets = ['TodayWidget', 'NewWidget'];

/// What the widget needs for two days, so that it is right in the morning before the app runs.
class Today {
  const Today(this.words, this.items, this.posts, this.api);

  final Json words;
  final List<Json> items;
  final List<Post> posts;
  final Api api;
}

Json _words(Strings t) => {
  'next': t.widgetNext('{time}'),
  'turn': t.widgetTurn,
  'free': t.widgetFree,
  'none': t.widgetNone,
  'none_text': t.widgetNoneText,
  'sign_in': t.widgetSignIn,
  'write': t.writePost,
  'idea': t.widgetIdea,
  'photo': t.widgetPhoto,
};

final todayProvider = FutureProvider<Today>((ref) async {
  if (ref.watch(sessionProvider.select((s) => s.state)) != SessionState.signedIn) {
    throw const ApiError(Trouble.signedOut);
  }
  final now = DateTime.now(), end = now.day0.plusDays(2);
  final all = await ref.watch(comingPostsProvider.future);
  final posts = [
    for (final p in all)
      if (p.due != null || (p.at!.isAfter(now) && p.at!.isBefore(end))) p,
  ].take(12).toList();
  final slots = await ref.watch(monthSlotsProvider(now.month1).future);
  // Close times are one choice, as on the page of the day.
  final free = <DateTime>[];
  for (final s in slots.where((s) => s.at.isAfter(now) && s.at.isBefore(end))) {
    final near = [...free, ...posts.map((p) => p.at!)];
    if (near.every((at) => s.at.difference(at).inMinutes.abs() >= 60)) free.add(s.at);
  }
  final items = <Json>[
    for (final p in posts)
      {
        'at': p.at!.millisecondsSinceEpoch,
        'text': p.text.replaceAll(RegExp(r'\s+'), ' ').characters.take(120).toString(),
        'networks': p.platforms.take(5).toList(),
        'turn': p.due != null,
        'path': p.due == null ? '/post/${p.id}' : '/ready/${p.id}?channel=${p.due!.channelId}',
        'cover': p.cover?.id,
      },
    for (final at in free.take(8))
      {'at': at.millisecondsSinceEpoch, 'free': true, 'path': '/compose'},
  ]..sort((a, b) => (a['at'] as int).compareTo(b['at'] as int));
  return Today(_words(ref.watch(stringsProvider)), items, posts, ref.watch(apiProvider));
});

Future<void> prepareTodayWidget() => HomeWidget.setAppGroupId(_group);

Future<void> _write(Json data) async {
  await HomeWidget.saveWidgetData<String>('today', jsonEncode(data));
  for (final name in _widgets) {
    await HomeWidget.updateWidget(name: name);
  }
}

Future<void> emptyTodayWidget(Strings t) async {
  for (var i = 0; i < _covers; i++) {
    await HomeWidget.saveWidgetData<String>('cover$i', null);
    await HomeWidget.saveWidgetData<String>('cover${i}_of', null);
  }
  await dropCovers();
  await _write({'words': _words(t), 'signed_out': true, 'items': const <Json>[]});
}

/// Pictures are kept for the posts that come next.
const _covers = 3;

Future<void> showToday(Today today) async {
  final files = <String, String>{}, marks = <String, String>{};
  final media = {
    for (final p in today.posts)
      if (p.cover case final Media cover) cover.id: cover,
  }.values.take(_covers).toList();
  // What is there already keeps its place.
  final free = <int>[];
  for (var i = 0; i < _covers; i++) {
    final of = await HomeWidget.getWidgetData<String>('cover${i}_of'),
        path = await HomeWidget.getWidgetData<String>('cover$i');
    if (path != null && media.any((m) => m.id == of)) {
      files[of!] = path;
    } else {
      free.add(i);
    }
  }
  for (final m in media.where((m) => !files.containsKey(m.id))) {
    final bytes = await coverBytes(today.api, m);
    if (bytes == null || free.isEmpty) continue;
    final i = free.removeAt(0);
    files[m.id] = await HomeWidget.saveFile('cover$i', bytes, extension: 'png');
    await HomeWidget.saveWidgetData<String>('cover${i}_of', m.id);
  }
  for (final platform in {for (final p in today.posts) ...p.platforms}) {
    final key = 'mark_$platform';
    final path =
        await HomeWidget.getWidgetData<String>(key) ??
        await () async {
          final bytes = await markBytes(platform);
          return bytes == null ? null : HomeWidget.saveFile(key, bytes, extension: 'png');
        }();
    if (path != null) marks[platform] = path;
  }
  await _write({
    'words': today.words,
    'items': [
      for (final item in today.items)
        {
          ...item,
          'cover': files[item['cover']],
          'networks': [for (final p in item['networks'] as List? ?? const []) ?marks[p]],
        },
    ],
  });
}

/// The same without the app on screen, after a push.
Future<void> refreshTodayWidget() async {
  final settings = await Settings.load();
  final own = ProviderContainer(
    overrides: [settingsProvider.overrideWith(() => SettingsNotifier(settings))],
  );
  try {
    await prepareTodayWidget();
    own.listen(todayProvider, (_, _) {});
    for (var i = 0; i < 100 && own.read(sessionProvider).state == SessionState.starting; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 50));
    }
    await showToday(await own.read(todayProvider.future));
  } catch (_) {
    // The next push, or opening the app, brings it up to date.
  } finally {
    own.dispose();
  }
}
