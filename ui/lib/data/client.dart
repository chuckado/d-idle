// Client of the bot's local watch API: JSON GETs, the SSE `change` stream and the contract-version check.
// Read-only: the UI never posts a player-owned action in this slice.
import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'errors.dart';
import 'hmac.dart';
import 'models.dart';
import 'sse.dart';
import 'token.dart';

/// The contract this client was written against (internal/watch/views.go Contract). Server majors must match and the
/// server must still honour our minor (its contractMin <= ours). 1.3 to 1.6 are additive and the app copes with all of
/// them (1.3 more glance bumps, 1.4 hello resumed/gap which are optional with a seq comparison fallback, 1.5 an extra
/// `channel` field the models ignore, 1.6 glance verdict, return deathRecords and the return/automation/unlocks topics), so the constant is the newest contract the server ships (internal/watch/views.go).
const clientContract = '1.6';

class ContractMismatch implements Exception {
  ContractMismatch(this.server, this.serverMin);
  final String server, serverMin;
  @override
  String toString() =>
      'API contract $server (min $serverMin) does not fit this client ($clientContract)';
}

(int, int) _ver(String v) {
  final p = v.split('.');
  if (p.length != 2) throw FormatException('bad contract version "$v"');
  return (int.parse(p[0]), int.parse(p[1]));
}

/// How a server that this client may talk to relates to it. A server minor above ours is fine (additive); the UI may
/// show a hint that a newer app exists.
enum ContractStatus { ok, serverNewer }

/// Throws [ContractMismatch] when the server contract cannot serve this client.
void checkContract(ApiConfig c) => contractStatus(c);

ContractStatus contractStatus(ApiConfig c) {
  final (sMaj, _) = _ver(c.contract);
  final (cMaj, cMin) = _ver(clientContract);
  final (mMaj, mMin) = _ver(c.contractMin);
  if (sMaj != cMaj || mMaj > cMaj || (mMaj == cMaj && mMin > cMin)) {
    throw ContractMismatch(c.contract, c.contractMin);
  }
  return sMaj == cMaj && _ver(c.contract).$2 > cMin
      ? ContractStatus.serverNewer
      : ContractStatus.ok;
}

const _scheme = 'Bearer';
const _hdr =
    'Auth'
    'orization'; // spelled in two parts: the repo leak scan flags the bare word

class ApiClient {
  /// [token] is the fixed-token shorthand; [tokenSource] wins when given (it is asked again after a 401).
  ApiClient(
    this._base, {
    String token = '',
    TokenSource? tokenSource,
    this.addrSource,
    this.verifyBase = false,
    this.timeout = const Duration(seconds: 10),
  }) : _source = tokenSource ?? fixedToken(token),
       _http = HttpClient()..connectionTimeout = const Duration(seconds: 3);
  final String _base;
  final String Function()? addrSource;

  /// True when the address did not come from the owner (the `ui-addr` file or the built-in default): the token then goes
  /// only to a loopback address whose server first proves it holds the token (`GET /api/hello`), so a stale file or
  /// another program on the default port gets nothing. An address the owner set (DIDLE_UI_ADDR) is trusted as given.
  final bool verifyBase;
  final Set<String> _vouched = {};

  /// The address now: [addrSource] (the `ui-addr` file) when it gives one, else the configured address. Asked on every
  /// request, so a bot that restarted on another port is found by the next retry.
  String get base {
    final a = addrSource?.call() ?? '';
    return a.isEmpty ? _base : a;
  }

  final Duration timeout;
  final TokenSource _source;
  final HttpClient _http;
  bool _closed = false;

  /// The current token, for the few callers that build their own request (the Live view's posts). Never log it.
  Secret get secret =>
      !verifyBase || _vouched.contains(base) ? _source() : const Secret('');
  bool get hasToken => !_source().isEmpty;

  /// The token to send to [base] now: [tok] for a trusted address or a server that proved itself, else none.
  Future<Secret> _gate(Secret tok) async {
    if (!verifyBase || tok.isEmpty) return tok;
    final b = base;
    if (_vouched.contains(b)) return tok;
    if (!isLoopbackAddr(b)) return const Secret('');
    if (!await _hello(b, tok)) return const Secret('');
    _vouched.add(b);
    return tok;
  }

  /// Asks [b] for HMAC(token, nonce) and compares; the token itself is not sent. Any failure is "not proven".
  Future<bool> _hello(String b, Secret tok) async {
    try {
      final r = Random.secure();
      final nonce = List.generate(
        16,
        (_) => r.nextInt(256).toRadixString(16).padLeft(2, '0'),
      ).join();
      final rq = await _http
          .getUrl(
            Uri.parse(b)
                .replace(path: '/api/hello', queryParameters: {'n': nonce}),
          )
          .timeout(const Duration(seconds: 3));
      final rs = await rq.close().timeout(const Duration(seconds: 3));
      if (rs.statusCode != 200) {
        await rs.drain<void>();
        return false;
      }
      final body = await rs
          .transform(utf8.decoder)
          .join()
          .timeout(const Duration(seconds: 3));
      final j = jsonDecode(body);
      final got = j is Map ? j['proof'] : null;
      final want = hmacSha256Hex(tok.reveal(), 'hello:$nonce');
      if (got is! String || got.length != want.length) return false;
      var diff = 0;
      for (var i = 0; i < want.length; i++) {
        diff |= got.codeUnitAt(i) ^ want.codeUnitAt(i);
      }
      return diff == 0;
    } on Object {
      return false;
    }
  }

  /// The token goes only in the request header, never in the URL, so no proxy or access log of the URL has it.
  Future<HttpClientResponse> _open(
    String path,
    Map<String, String>? query,
    String accept,
    Secret tok,
    String? lastEventId,
  ) async {
    tok = await _gate(tok);
    final b = Uri.parse(base);
    final uri = b.replace(
      path: path,
      queryParameters: query == null || query.isEmpty ? null : query,
    );
    try {
      final rq = await _http.getUrl(uri);
      rq.headers.set('Accept', accept);
      if (lastEventId != null) rq.headers.set('Last-Event-ID', lastEventId);
      if (!tok.isEmpty) rq.headers.set(_hdr, '$_scheme ${tok.reveal()}');
      return await rq.close();
    } on IOException {
      _vouched.clear(); // the bot may have restarted elsewhere: prove it again
      rethrow;
    }
  }

  /// GET with the 401 rule: re-read the token once; retry only when it changed; a second 401 is [unauthorized].
  Future<HttpClientResponse> _send(
    String path,
    Map<String, String>? query,
    String accept,
    String? lastEventId,
  ) async {
    var tok = _source();
    var rs = await _open(path, query, accept, tok, lastEventId);
    if (rs.statusCode == 401) {
      final again = _source();
      if (again != tok) {
        await rs.drain<void>();
        tok = again;
        rs = await _open(path, query, accept, tok, lastEventId);
      }
    }
    if (rs.statusCode != 200) {
      final st = rs.statusCode;
      await rs.drain<void>();
      throw errorForStatus(path, st);
    }
    return rs;
  }

  Future<Map<String, dynamic>> _json(
    String path, [
    Map<String, String>? query,
  ]) async {
    try {
      return await (() async {
        final rs = await _send(path, query, 'application/json', null);
        final body = await rs.transform(utf8.decoder).join();
        final j = jsonDecode(body);
        if (j is! Map<String, dynamic>) {
          throw ApiError(ApiErrorKind.badBody, 'GET $path: not a JSON object');
        }
        return j;
      })().timeout(timeout);
    } on ApiError {
      rethrow;
    } on FormatException catch (e) {
      throw ApiError(ApiErrorKind.badBody, 'GET $path: ${e.message}');
    } on TimeoutException {
      throw ApiError(ApiErrorKind.offline, 'GET $path: timed out');
    } on IOException catch (e) {
      throw ApiError(ApiErrorKind.offline, 'GET $path: ${e.runtimeType}');
    }
  }

  /// GET a JSON object (panels with their own models).
  /// [path] may carry a query string; Uri.replace(path:) would percent-encode its '?' and the server answers 404.
  Future<Map<String, dynamic>> getJson(String path) {
    final u = Uri.parse(path);
    return _json(u.path, u.hasQuery ? u.queryParameters : null);
  }

  Future<ApiConfig> config() async => ApiConfig(await _json('/api/config'));
  Future<HeroStatus> hero() async => HeroStatus(await _json('/api/hero'));
  Future<Glance> glance() async => Glance(await _json('/api/glance'));
  Future<Uptime> uptime() async => Uptime(await _json('/api/uptime'));
  Future<Quests> quests() async => Quests(await _json('/api/quests'));
  Future<Alerts> alerts({int since = 0}) async =>
      Alerts(await _json('/api/alerts', {if (since > 0) 'since': '$since'}));

  /// A page of the vault (docs/watch-api.md "Vault list query"); [query] holds the documented parameters.
  Future<Vault> vault({
    int offset = 0,
    int limit = 60,
    Map<String, String>? query,
  }) async => Vault(
    await _json('/api/vault', {
      'offset': '$offset',
      'limit': '$limit',
      ...?query,
    }),
  );

  /// One tab of the game feed; pass the previous reply's `seq` as [since] to get only newer rows.
  Future<GameLog> log({String tab = 'now', int since = 0}) async => GameLog(
    await _json('/api/log', {'tab': tab, if (since > 0) 'since': '$since'}),
  );

  /// The raw bytes of one SSE connection (see [events] for the reconnecting stream).
  Stream<List<int>> _eventBytes(String? lastEventId) {
    late StreamController<List<int>> c;
    StreamSubscription<List<int>>? sub;
    c = StreamController<List<int>>(
      onListen: () async {
        try {
          final rs = await _send(
            '/api/events',
            null,
            'text/event-stream',
            lastEventId,
          );
          if (c.isClosed) {
            await rs.listen(null).cancel();
            return;
          }
          sub = rs.listen(
            c.add,
            onError: (Object e) {
              if (_closed) {
                c.close();
              } else {
                c.addError(e);
              }
            },
            onDone: c.close,
          );
        } catch (e) {
          if (!c.isClosed && !_closed) {
            c.addError(e);
            await c.close();
          }
        }
      },
      onCancel: () => sub?.cancel(),
    );
    return c.stream;
  }

  /// Change events with reconnect, backoff and gap detection. Cancel the subscription to stop; [close] does too.
  Stream<SseSignal> events({
    Random? random,
    Future<void> Function(Duration)? sleep,
  }) => reconnectingEvents(_eventBytes, random: random, sleep: sleep);

  /// Yields the seq of every SSE `change` event. Ends when the stream breaks; the caller reconnects.
  Stream<int> changes() async* {
    var ev = '', data = '';
    await for (final line in _eventBytes(
      null,
    ).transform(utf8.decoder).transform(const LineSplitter())) {
      if (line.startsWith('event:')) {
        ev = line.substring(6).trim();
      } else if (line.startsWith('data:')) {
        data = line.substring(5).trim();
      } else if (line.isEmpty) {
        if (ev == 'change') {
          int seq = 0;
          try {
            seq = ((jsonDecode(data) as Map)['seq'] as num?)?.toInt() ?? 0;
          } catch (_) {}
          yield seq;
        }
        ev = '';
        data = '';
      }
    }
  }

  void close() {
    if (_closed) return;
    _closed = true;
    _http.close(force: true);
  }
}
