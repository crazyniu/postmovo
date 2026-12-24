import 'dart:convert';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/core/api.dart';
import 'package:postmovo/features/compose/composer.dart';
import 'package:postmovo/features/compose/kept.dart';
import 'package:postmovo/features/compose/versions_page.dart';

/// Holds one post like the server does: revisions, conflicts, and one answer per key.
class _Server implements HttpClientAdapter {
  Json? post;
  List<Json> accounts = [];
  final calls = <String>[], _answers = <String, (String, String)>{};

  /// The next change arrives, but its answer does not.
  bool loseAnswer = false;

  @override
  Future<ResponseBody> fetch(RequestOptions o, Stream<Uint8List>? _, Future<void>? _) async {
    final path = o.path, key = o.headers['Idempotency-Key'] as String?;
    if (o.method != 'GET' && !path.contains('resolve')) calls.add('${o.method} $path');
    if (path.contains('resolve')) return _say(200, {'accounts': accounts});
    if (o.method == 'GET') return _say(200, post!);
    final sent = jsonEncode(o.data);
    if (key != null && _answers[key] != null) {
      final (body, answer) = _answers[key]!;
      return body == sent ? _say(200, jsonDecode(answer) as Json) : _say(409, {'detail': 'key'});
    }
    final body = o.data as Json, now = post;
    if (now != null && body['expected_revision'] != now['revision']) {
      return _say(409, {'detail': 'changed', 'code': 'revision_conflict'});
    }
    write(
      text: ((body['segments'] as List?)?.first as Json?)?['body'] as String?,
      status: path.endsWith('publish-now')
          ? 'publishing'
          : (path.endsWith('schedule') || body['scheduled_at'] != null ? 'scheduled' : null),
      at: body['scheduled_at'] as String?,
    );
    if (key != null) _answers[key] = (sent, jsonEncode(post));
    if (loseAnswer) {
      loseAnswer = false;
      throw DioException.connectionError(requestOptions: o, reason: 'lost');
    }
    return _say(200, post!);
  }

  void write({String? text, String? status, String? at}) {
    final now = post;
    post = {
      'id': 'post-1',
      'revision': (now?['revision'] as int? ?? 0) + 1,
      'status': status ?? now?['status'] ?? 'draft',
      'scheduled_at': at ?? now?['scheduled_at'],
      'updated_at': '2026-12-24T08:00:00Z',
      'segments': [
        {'id': 'part-1', 'body': text ?? ((now?['segments'] as List?)?.first as Json?)?['body']},
      ],
      'renditions': <Object>[],
    };
  }

  static ResponseBody _say(int status, Json body) => ResponseBody.fromString(
    jsonEncode(body),
    status,
    headers: {
      'content-type': ['application/json'],
    },
  );

  @override
  void close({bool force = false}) {}
}

void main() {
  late _Server server;
  Composer writer() {
    final api = Api(token: null, onSignedOut: () {})..dio.httpClientAdapter = server;
    return Composer(api, 'ws-1');
  }

  setUp(() {
    TestWidgetsFlutterBinding.ensureInitialized().defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('plugins.flutter.io/path_provider'),
      (_) async => Directory.systemTemp.createTempSync('postmovo').path,
    );
    server = _Server();
  });
  String text() => ((server.post!['segments'] as List).first as Json)['body'] as String;

  test('a new post whose answer was lost is not created twice', () async {
    final post = writer()..first.text = 'Hello';
    server.loseAnswer = true;
    await expectLater(post.store(), throwsA(isA<ApiError>()));
    expect(post.state, SaveState.kept);
    post.first.text = 'Hello again';
    await post.store();
    expect(server.calls, ['POST /publications', 'POST /publications', 'PUT /publications/post-1']);
    expect((server.post!['revision'], text()), (2, 'Hello again'));
  });

  test('a change made elsewhere is never written over', () async {
    final post = writer()..first.text = 'Fresh beans';
    await post.store();
    server.write(text: 'Fresh beans from Yunlin');
    post.first.text = 'Fresh beans today';
    await expectLater(post.store(), throwsA(isA<ApiError>()));
    expect(text(), 'Fresh beans from Yunlin');
    expect(post.first.text, 'Fresh beans today');
    expect(post.theirs, isNotNull);
    await expectLater(post.store(), throwsA(isA<ApiError>()));
    expect(text(), 'Fresh beans from Yunlin');
  });

  test('a post that went out meanwhile keeps the new text as a draft of its own', () async {
    final post = writer()..first.text = 'One';
    await post.store();
    server.write(status: 'published');
    post.first.text = 'Two';
    await expectLater(post.store(), throwsA(isA<ApiError>()));
    expect((post.id, post.first.text, post.refused), (null, 'Two', Composer.outMark));
  });

  test('"post now" pressed long ago asks instead of posting', () async {
    final post = writer()..first.text = 'Lunch is ready';
    post.wish = Wish(pressed: DateTime.now().subtract(const Duration(hours: 1)));
    expect(await post.deliver(), true);
    expect(server.calls, ['POST /publications']);
    expect((server.post!['status'], post.late == null, post.wish), ('draft', false, null));
  });

  test('"post now" whose answer was lost goes out once', () async {
    final post = writer()..first.text = 'Lunch is ready';
    await post.store();
    post.wish = Wish(pressed: DateTime.now());
    server.write(status: 'publishing');
    expect(await post.deliver(), true);
    expect(server.calls.where((c) => c.endsWith('publish-now')), isEmpty);
    expect((post.refused, post.theirs), (null, null));
  });

  test('a needed setting that shows its default is sent, one without stays open', () async {
    server.accounts = [
      {
        'account_id': 'ch-1',
        'settings': [
          for (final (key, own) in [('method', 'DIRECT_POST'), ('audience', null)])
            {
              'key': key,
              'type': 'select',
              'scope': 'destination',
              'required': true,
              'default': own,
            },
        ],
      },
    ];
    final post = writer()..channels.add('ch-1');
    post.touch(save: false);
    await Future<void>.delayed(const Duration(milliseconds: 900));
    expect(post.version('ch-1').settings, {'method': 'DIRECT_POST'});
  });

  test('the name follows the first line until somebody names the post', () {
    final post = writer();
    void had(String title, String body) => post.saved = {
      'title': title,
      'segments': [
        {'id': 'a', 'body': body},
      ],
    };
    post.first.text = 'Three new coffees\nand more';
    expect(post.title, 'Three new coffees');
    had('Three', 'Three');
    expect(post.title, 'Three new coffees', reason: 'saved in the middle of a word');
    Json named(String title) =>
        Version.of({
          'title': title,
          'segments': [
            {'publication_segment_id': 'a', 'title_override': title, 'media_inherited': true},
          ],
        }).input(
          'ch-1',
          [Part(id: 'a')],
          title: post.title,
          was: 'Three',
        );
    expect(named('Three')['title'], 'Three new coffees');
    expect(((named('Three')['segments'] as List).first as Json)['title_override'], isNull);
    expect(named('For YouTube')['title'], 'For YouTube');
    had('Spring launch', 'Three');
    expect(post.title, 'Spring launch');
  });

  test('parts written here reach a thread, a part taken away leaves nothing behind', () async {
    final post = writer()..channels.add('ch-1');
    post.first.text = 'One';
    post.fits = {
      'ch-1': Fit({
        'output_profile': 'threads.post',
        'available_formats': [
          {'output_profile': 'threads.post', 'compatible': true},
          {'output_profile': 'threads.thread', 'compatible': true},
        ],
      }),
    };
    expect(post.canGoOn, isTrue);
    post.addPart();
    post.parts[1].text = 'Two';
    Json sent() => post.version('ch-1').input('ch-1', post.parts);
    expect(sent()['output_profile'], 'threads.thread');
    expect(sent().containsKey('segments'), isFalse);

    // As the server answers: one row for each part.
    Json row(String id) => {
      'publication_segment_id': id,
      if (id == 'a') 'title_override': 'One',
      'media_inherited': true,
      'settings': null,
    };
    post.parts = [Part(id: 'a', text: 'One'), Part(id: 'b', text: 'Two')];
    post.versions['ch-1'] = Version.of({
      'title': 'One',
      'output_profile': 'threads.thread',
      'format_locked': true,
      'segments': [row('a'), row('b')],
    });
    expect(post.canGoOn, isTrue);
    post.addPart();
    expect(sent().containsKey('segments'), isFalse, reason: 'the third part would be left out');
    post
      ..removePart(2)
      ..removePart(1);
    expect(
      [for (final s in sent()['segments'] as List) (s as Json)['publication_segment_id']],
      ['a'],
    );
    expect(sent()['format_locked'], isFalse);
    post.settle();
  });

  test('both versions mark only what the other does not have', () {
    final (a, b) = differences('Three new coffees today', 'Three coffees from today');
    String marked(List<(String, bool)> p) => p.where((x) => x.$2).map((x) => x.$1.trim()).join();
    expect((marked(a), marked(b)), ('new', 'from'));
    expect(marked(differences('今天有新豆', '今天有好豆').$1), '新');
  });
}
