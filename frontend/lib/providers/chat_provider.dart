import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../models/user_model.dart';
import '../services/chat_service.dart';
import 'auth_provider.dart';

final chatServiceProvider = Provider<ChatService>((ref) {
  final authService = ref.watch(authServiceProvider);
  final apiService = ref.watch(apiServiceProvider);
  final service = ChatService(authService: authService, apiService: apiService);
  ref.onDispose(() => service.dispose());
  return service;
});

final usersListProvider = FutureProvider<List<UserModel>>((ref) async {
  final authService = ref.read(authServiceProvider);
  final apiService = ref.read(apiServiceProvider);

  final token = await authService.getIdToken();
  if (token == null) return [];

  final response = await apiService.getAllUsers(token: token);
  final List<dynamic> data = response.data;
  return data.map((json) => UserModel.fromJson(json as Map<String, dynamic>)).toList();
});
