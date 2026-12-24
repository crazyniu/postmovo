import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'offline.dart';
import 'session.dart';

/// Where the app's server is. Tests on a phone set another one with --dart-define.
const serverUrl = String.fromEnvironment(
  'POSTMOVO_SERVER',
  defaultValue: 'https://app.postmovo.com',
);

typedef Json = Map<String, dynamic>;

/// What went wrong, in the few ways a screen treats differently.
enum Trouble { offline, signedOut, notAllowed, gone, conflict, refused, server }

class ApiError implements Exception {
  const ApiError(this.trouble, {this.status, this.detail, this.code});

  final Trouble trouble;
  final int? status;

  /// Passes by itself: worth trying again later without asking anybody.
  bool get passing => trouble == Trouble.offline || trouble == Trouble.server || status == 429;

  /// What a plan does not cover comes with a sentence to show; the rest is a list for developers.
  String get forPeople => status == 402 ? detail ?? '' : '';

  /// X charges for posts with a link, and none are left. The server's sentence offers more of them
  /// for a price that is paid on the web, which the stores let no app say.
  bool get linkOnX => code == 'x_links_required';

  /// The server's own sentence. Only kept where it is written for people.
  final String? detail;
  final String? code;

  factory ApiError.of(DioException e) {
    final response = e.response;
    if (response == null) return const ApiError(Trouble.offline);
    final status = response.statusCode ?? 0;
    final data = response.data;
    final body = data is Map ? data : const {};
    final spoken = const {400, 402, 409, 422}.contains(status) ? body['detail'] as String? : null;
    return ApiError(
      switch (status) {
        401 => Trouble.signedOut,
        402 || 403 => Trouble.notAllowed,
        404 || 410 => Trouble.gone,
        409 => Trouble.conflict,
        >= 400 && < 500 => Trouble.refused,
        _ => Trouble.server,
      },
      status: status,
      detail: spoken,
      code: body['code'] as String?,
    );
  }

  @override
  String toString() => 'ApiError($trouble, $status, $code)';
}

class Api {
  Api({required String? token, required void Function() onSignedOut})
    : dio = Dio(
        BaseOptions(
          baseUrl: '$serverUrl/api/v1',
          connectTimeout: const Duration(seconds: 12),
          receiveTimeout: const Duration(seconds: 40),
          headers: {
            'Authorization': ?(token == null ? null : 'Bearer $token'),
            'X-OpenPost-Client': Platform.isIOS ? 'ios' : 'android',
          },
        ),
      ) {
    dio.interceptors.add(
      InterceptorsWrapper(
        onError: (e, next) {
          // Some actions answer 401 to ask for a fresh sign-in; only this challenge ends the session.
          final challenge = e.response?.headers.value('www-authenticate') ?? '';
          if (e.response?.statusCode == 401 && challenge.contains('invalid_token')) onSignedOut();
          next.next(e);
        },
      ),
    );
  }

  final Dio dio;

  Future<T> _run<T>(Future<Response<dynamic>> Function() call) async {
    try {
      final body = (await call()).data, data = body == '' ? null : body;
      // Lists the server has nothing for come as null, an answer without content as ''.
      return (data ?? (<Object?>[] is T ? <Object?>[] : <String, dynamic>{})) as T;
    } on DioException catch (e) {
      throw ApiError.of(e);
    }
  }

  /// Without a connection the last answer counts.
  Future<T> _read<T>(String path, Json? query) async {
    final asked = _clean(query), question = '$path ${jsonEncode(asked)}';
    try {
      final answer = await _run<T>(() => dio.get(path, queryParameters: asked));
      unawaited(Shelf.keep(question, answer));
      return answer;
    } on ApiError catch (e) {
      if (e.trouble != Trouble.offline) rethrow;
      final last = await Shelf.find(question);
      if (last is! T || last == null) rethrow;
      return last;
    }
  }

  Future<Json> get(String path, [Json? query]) => _read(path, query);
  Future<List<Json>> list(String path, [Json? query]) async =>
      (await _read<List<dynamic>>(path, query)).cast<Json>();

  Future<Json> post(String path, [Object? body, Json? query]) =>
      _run(() => dio.post(path, data: body, queryParameters: _clean(query)));

  /// A request that may be sent again after a lost answer: the server does it once per [key].
  Future<Json> postOnce(String path, String key, Object? body) => _run(
    () => dio.post(
      path,
      data: body,
      options: Options(headers: {'Idempotency-Key': key}),
    ),
  );
  Future<Json> put(String path, [Object? body]) => _run(() => dio.put(path, data: body));
  Future<Json> patch(String path, [Object? body]) => _run(() => dio.patch(path, data: body));
  Future<Json> delete(String path, [Json? query, Object? body]) =>
      _run(() => dio.delete(path, data: body, queryParameters: _clean(query)));

  static Json? _clean(Json? query) =>
      query == null ? null : ({...query}..removeWhere((_, value) => value == null || value == ''));
}

final apiProvider = Provider<Api>((ref) {
  final token = ref.watch(sessionProvider.select((s) => s.token));
  return Api(token: token, onSignedOut: () => ref.read(sessionProvider.notifier).drop());
});

/// Pictures behind /media need the same sign-in; other addresses must never see it.
Map<String, String> mediaHeaders(String url, String? token) =>
    token != null && url.startsWith('$serverUrl/') ? {'Authorization': 'Bearer $token'} : const {};

String mediaUrl(String url) => url.startsWith('/') ? '$serverUrl$url' : url;
