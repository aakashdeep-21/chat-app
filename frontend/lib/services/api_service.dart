import 'dart:io' show Platform;

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart' show kIsWeb;

class ApiService {
  static const _serverHost = '13.201.4.144';

  late final Dio _dio;

  ApiService() {
    _dio = Dio(BaseOptions(
      baseUrl: _baseUrl,
      connectTimeout: const Duration(seconds: 10),
      receiveTimeout: const Duration(seconds: 10),
      headers: {'Content-Type': 'application/json'},
    ));
  }

  static String get _baseUrl {
    if (kIsWeb) return 'http://$_serverHost';
    return 'http://$_serverHost';
  }

  Future<Response> registerUser({
    required String token,
    required String email,
    required String displayName,
  }) async {
    return await _dio.post(
      '/api/users/register',
      data: {
        'email': email,
        'display_name': displayName,
      },
      options: Options(
        headers: {'Authorization': 'Bearer $token'},
      ),
    );
  }

  Future<Response> getAllUsers({required String token}) async {
    return await _dio.get(
      '/api/users',
      options: Options(
        headers: {'Authorization': 'Bearer $token'},
      ),
    );
  }

  Future<Response> getMessages({
    required String token,
    required String userId,
  }) async {
    return await _dio.get(
      '/api/messages/$userId',
      options: Options(
        headers: {'Authorization': 'Bearer $token'},
      ),
    );
  }

  static String get wsBaseUrl {
    return 'ws://$_serverHost';
  }
}
