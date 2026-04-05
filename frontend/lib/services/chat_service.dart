import 'dart:async';
import 'dart:convert';

import 'package:web_socket_channel/web_socket_channel.dart';

import '../models/message_model.dart';
import 'api_service.dart';
import 'auth_service.dart';

class ChatService {
  final AuthService _authService;
  final ApiService _apiService;

  WebSocketChannel? _channel;
  final _messageController = StreamController<MessageModel>.broadcast();
  final _readReceiptController = StreamController<String>.broadcast();
  bool _isConnected = false;

  ChatService({
    required AuthService authService,
    required ApiService apiService,
  })  : _authService = authService,
        _apiService = apiService;

  Stream<MessageModel> get messageStream => _messageController.stream;
  Stream<String> get readReceiptStream => _readReceiptController.stream;
  bool get isConnected => _isConnected;

  Future<void> connect() async {
    if (_isConnected) return;

    final token = await _authService.getIdToken();
    if (token == null) return;

    final uri = Uri.parse('${ApiService.wsBaseUrl}/ws?token=$token');
    _channel = WebSocketChannel.connect(uri);
    _isConnected = true;

    _channel!.stream.listen(
      (data) {
        final json = jsonDecode(data as String) as Map<String, dynamic>;
        final type = json['type'] as String?;

        if (type == 'message') {
          _messageController.add(MessageModel.fromJson(json));
        } else if (type == 'read_receipt') {
          _readReceiptController.add(json['reader_id'] as String);
        }
      },
      onError: (_) {
        _isConnected = false;
      },
      onDone: () {
        _isConnected = false;
      },
    );
  }

  void sendMessage({required String receiverId, required String text}) {
    if (_channel == null || !_isConnected) return;

    _channel!.sink.add(jsonEncode({
      'type': 'message',
      'receiver_id': receiverId,
      'text': text,
    }));
  }

  void sendReadReceipt({required String senderUid}) {
    if (_channel == null || !_isConnected) return;

    _channel!.sink.add(jsonEncode({
      'type': 'read_receipt',
      'receiver_id': senderUid,
    }));
  }

  Future<List<MessageModel>> getChatHistory(String otherUserId) async {
    final token = await _authService.getIdToken();
    if (token == null) return [];

    final response = await _apiService.getMessages(
      token: token,
      userId: otherUserId,
    );

    final List<dynamic> data = response.data;
    return data.map((json) => MessageModel.fromJson(json)).toList();
  }

  void disconnect() {
    _channel?.sink.close();
    _channel = null;
    _isConnected = false;
  }

  void dispose() {
    disconnect();
    _messageController.close();
    _readReceiptController.close();
  }
}
