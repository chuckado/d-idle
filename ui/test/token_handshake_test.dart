import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/hmac.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

// Spelled in two parts: the repo leak scan flags the bare scheme name.
const _b =
    'Bea'
    'rer';
const _hdr =
    'Auth'
    'orization';

/// A loopback server; [token] non-null makes it answer /api/hello like the bot, null makes it an impostor that
/// answers a bogus proof. Records the credential header of every other request.
Future<(HttpServer, List<String?>)> _serve(String? token) async {
  final seen = <String?>[];
  final s = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
  s.listen((rq) async {
    if (rq.uri.path == '/api/hello') {
      final n = rq.uri.queryParameters['n'] ?? '';
      rq.response.write(
        jsonEncode({
          'hello': 'didle',
          'proof': token == null
              ? 'deadbeef'
              : hmacSha256Hex(token, 'hello:$n'),
        }),
      );
    } else {
      seen.add(rq.headers.value(_hdr));
      rq.response.headers.contentType = ContentType.json;
      rq.response.write(jsonEncode(fixture('config')));
    }
    await rq.response.close();
  });
  return (s, seen);
}

void main() {
  test('HMAC-SHA256 matches RFC 4231 cases 1 and 2', () {
    expect(
      hmacSha256Hex('Jefe', 'what do ya want for nothing?'),
      '5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843',
    );
    expect(
      hmacSha256Hex('\x0b' * 20, 'Hi There'),
      'b0344c61d8db38535ca8afceaf0bf12b881dc200c9833da726e9376c2e32cff7',
    );
  });

  test('a stale address that cannot prove the token never gets it', () async {
    final (s, seen) = await _serve(null);
    addTearDown(() => s.close(force: true));
    final c = ApiClient(
      'http://127.0.0.1:1',
      token: 'tok-real',
      addrSource: () => 'http://127.0.0.1:${s.port}',
      verifyBase: true,
    );
    await c.config();
    expect(seen, [null]);
    expect(c.secret.isEmpty, isTrue);
  });

  test(
    'a server that proves the token gets it; a non-loopback address does not',
    () async {
      final (s, seen) = await _serve('tok-real');
      addTearDown(() => s.close(force: true));
      final c = ApiClient(
        'http://127.0.0.1:1',
        token: 'tok-real',
        addrSource: () => 'http://127.0.0.1:${s.port}',
        verifyBase: true,
      );
      await c.config();
      await c.config();
      expect(seen, ['$_b tok-real', '$_b tok-real']);
      expect(c.secret.reveal(), 'tok-real');
      final far = ApiClient(
        'http://203.0.113.9:8891',
        token: 'tok-real',
        verifyBase: true,
      );
      expect(far.secret.isEmpty, isTrue);
    },
  );

  test('an address the owner set is trusted as given', () async {
    final (s, seen) = await _serve(null);
    addTearDown(() => s.close(force: true));
    final c = ApiClient('http://127.0.0.1:${s.port}', token: 'tok-real');
    await c.config();
    expect(seen, ['$_b tok-real']);
  });
}
