import 'dart:io' show Platform;

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart' show kIsWeb;

class ApiService {
  // Your computer's LAN IP — phone must be on the same WiFi network.
  // Update this if your IP changes.
  static const _serverHost = '192.168.1.25';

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
    if (kIsWeb) return 'http://localhost:8080';
    if (Platform.isAndroid) return 'http://$_serverHost:8080';
    return 'http://localhost:8080';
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
    if (kIsWeb) return 'ws://localhost:8080';
    if (Platform.isAndroid) return 'ws://$_serverHost:8080';
    return 'ws://localhost:8080';
  }
}
