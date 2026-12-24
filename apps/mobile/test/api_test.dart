import 'dart:convert';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:postmovo/core/api.dart';

void main() {
  late HttpServer server;
  late Api api;
  var signedOut = false;

  setUp(() async {
    signedOut = false;
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen((request) async {
      final answer = request.response..headers.contentType = ContentType.json;
      switch (request.uri.path) {
        case '/empty':
          answer.statusCode = 204;
        case '/nothing':
          answer.write('null');
        case '/limit':
          answer
            ..statusCode = 402
            ..write(jsonEncode({'detail': 'The Free plan holds 10 scheduled posts per channel.'}));
        case '/ended':
          answer
            ..statusCode = 401
            ..headers.set('www-authenticate', 'Bearer error="invalid_token"');
        case '/confirm':
          answer.statusCode = 401;
      }
      await answer.close();
    });
    api = Api(token: 'a', onSignedOut: () => signedOut = true)
      ..dio.options = BaseOptions(baseUrl: 'http://127.0.0.1:${server.port}');
  });
  tearDown(() => server.close(force: true));

  test('an answer without content is an empty one', () async {
    expect(await api.post('/empty'), isEmpty);
    expect(await api.post('/nothing'), isEmpty);
  });

  test('a limit of the plan keeps the words of the server', () async {
    await expectLater(
      api.post('/limit'),
      throwsA(
        isA<ApiError>()
            .having((e) => e.trouble, 'trouble', Trouble.notAllowed)
            .having((e) => e.detail, 'detail', contains('10 scheduled posts')),
      ),
    );
  });

  test('only an ended session signs the person out', () async {
    await expectLater(api.post('/confirm'), throwsA(isA<ApiError>()));
    expect(signedOut, isFalse);
    await expectLater(api.post('/ended'), throwsA(isA<ApiError>()));
    expect(signedOut, isTrue);
  });
}
