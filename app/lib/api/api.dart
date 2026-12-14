import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

import 'models.dart';

/// Client for the Go core's localhost control API.
class CoreApi {
  final int port;
  final String token;
  final http.Client _http = http.Client();

  CoreApi(this.port, this.token);

  Uri _u(String path) => Uri.parse('http://127.0.0.1:$port$path');
  Map<String, String> get _h => {'Authorization': 'Bearer $token', 'Content-Type': 'application/json'};

  Future<dynamic> _req(String method, String path, [Object? body]) async {
    final req = http.Request(method, _u(path))..headers.addAll(_h);
    if (body != null) req.body = jsonEncode(body);
    final resp = await http.Response.fromStream(await _http.send(req).timeout(const Duration(seconds: 15)));
    final data = resp.body.isEmpty ? null : jsonDecode(resp.body);
    if (resp.statusCode != 200) {
      throw CoreError(data is Map ? (data['error'] ?? 'error ${resp.statusCode}') : 'error ${resp.statusCode}');
    }
    return data;
  }

  Future<Map<String, dynamic>> state() async => (await _req('GET', '/api/state')) as Map<String, dynamic>;

  Future<String> send({String? to, String? addr, List<String> paths = const [], String? text}) async {
    final r = await _req('POST', '/api/send', {
      'to': ?to,
      'addr': ?addr,
      'paths': paths,
      if (text != null && text.isNotEmpty) 'text': text,
    });
    return r['id'];
  }

  /// Same files/text to several devices at once (each gets its own transfer).
  /// Returns peer ID → transfer ID; devices that could not be started are
  /// reported in [SendManyResult.errors].
  Future<SendManyResult> sendMany({List<String> to = const [], bool all = false, List<String> paths = const [], String? text}) async {
    final r = await _req('POST', '/api/send-many', {
      if (all) 'all': true else 'to': to,
      'paths': paths,
      if (text != null && text.isNotEmpty) 'text': text,
    });
    return SendManyResult(
      Map<String, String>.from(r['ids'] ?? const {}),
      Map<String, String>.from(r['errors'] ?? const {}),
    );
  }

  Future<void> decide(String offerId, bool accept) => _req('POST', '/api/offers/$offerId', {'accept': accept});
  Future<void> cancel(String transferId) => _req('POST', '/api/transfers/$transferId/cancel');
  Future<void> clearFinished() => _req('POST', '/api/transfers/clear');
  Future<void> refresh() => _req('POST', '/api/refresh');
  Future<Peer> addAddress(String addr) async => Peer.fromJson(await _req('POST', '/api/addresses', {'addr': addr}));
  Future<void> removeAddress(String addr) => _req('DELETE', '/api/addresses/${Uri.encodeComponent(addr)}');
  Future<Settings> updateSettings(Settings s) async =>
      Settings.fromJson(await _req('PUT', '/api/settings', s.toJson()));

  Future<List<ChatMessage>> messages(String peerId) async =>
      [for (final m in (await _req('GET', '/api/chats/$peerId')) as List) ChatMessage.fromJson(m)];
  Future<void> sendChat(String peerId, String text) =>
      _req('POST', '/api/chats/$peerId/messages', {'text': text});
  Future<void> markRead(String peerId) => _req('POST', '/api/chats/$peerId/read');
  Future<void> deleteChat(String peerId) => _req('DELETE', '/api/chats/$peerId');

  /// Reports text the user copied; returns how many devices it was sent to.
  Future<int> localClipboard(String text) async =>
      ((await _req('POST', '/api/clipboard', {'text': text}))['sent'] ?? 0) as int;

  /// Server-Sent Events stream. Ends when the connection drops.
  Stream<CoreEvent> events() async* {
    final client = http.Client();
    try {
      final req = http.Request('GET', _u('/api/events'))..headers.addAll(_h);
      final resp = await client.send(req);
      if (resp.statusCode != 200) throw CoreError('events: HTTP ${resp.statusCode}');
      await for (final line in resp.stream.transform(utf8.decoder).transform(const LineSplitter())) {
        if (!line.startsWith('data: ')) continue;
        final j = jsonDecode(line.substring(6));
        yield CoreEvent(j['type'], j['data']);
      }
    } finally {
      client.close();
    }
  }
}

class SendManyResult {
  final Map<String, String> ids, errors;
  SendManyResult(this.ids, this.errors);
}

class CoreError implements Exception {
  final String message;
  CoreError(this.message);
  @override
  String toString() => message;
}
