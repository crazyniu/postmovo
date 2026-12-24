import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// The server describes settings, notices and problems of the networks in English. These are the
/// same words in the reader's language, from the list the web app uses
/// (`apps/web/src/lib/postmovo/composer/catalog-words`). A text that is missing stays English.
class Words {
  const Words(this._exact, this._patterns);

  /// Texts with a value in them, "over the %d limit", are tried in the order of the list.
  factory Words.of(Map<String, dynamic> list) {
    final exact = <String, String>{}, patterns = <(RegExp, String)>[];
    list.forEach((text, words) {
      if (!text.contains('%')) {
        exact[text] = words as String;
      } else {
        final source = text.split(RegExp(r'%(?:\.\d+)?[dsfv]')).map(RegExp.escape).join('(.+?)');
        patterns.add((RegExp('^$source\$'), words as String));
      }
    });
    return Words(exact, patterns);
  }

  final Map<String, String> _exact;
  final List<(RegExp, String)> _patterns;

  String call(String text) {
    if (_exact[text] case final String words) return words;
    for (final (match, words) in _patterns) {
      final found = match.firstMatch(text);
      if (found == null) continue;
      return words.replaceAllMapped(RegExp(r'\$(\d)'), (m) {
        final n = int.parse(m[1]!), value = n <= found.groupCount ? found[n]! : '';
        return _exact[value] ?? value;
      });
    }
    return text;
  }

  static const _known = {
    'content_posting_method:DIRECT_POST': 'Post directly',
    'content_posting_method:UPLOAD': 'Send to inbox',
    'privacy_level:PUBLIC_TO_EVERYONE': 'Everyone',
    'privacy_level:MUTUAL_FOLLOW_FRIENDS': 'Friends',
    'privacy_level:FOLLOWER_OF_CREATOR': 'Followers',
    'privacy_level:SELF_ONLY': 'Only me',
  };

  /// "PUBLIC_TO_EVERYONE" as a person would say it.
  String choice(String key, String code) {
    final plain = code
        .replaceAllMapped(RegExp('([a-z])([A-Z])'), (m) => '${m[1]} ${m[2]}')
        .replaceAll(RegExp('[_-]+'), ' ')
        .trim()
        .toLowerCase();
    return this(
      _known['$key:$code'] ?? (plain.isEmpty ? code : plain[0].toUpperCase() + plain.substring(1)),
    );
  }
}

final wordsProvider = FutureProvider.family<Words, String>((ref, language) async {
  if (language != 'zh') return const Words({}, []);
  Future<Map<String, dynamic>> read(String name) async =>
      jsonDecode(await rootBundle.loadString('assets/words/$name.json')) as Map<String, dynamic>;
  return Words.of({...await read(language), ...await read('${language}_app')});
});
