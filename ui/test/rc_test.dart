// RC packaging helpers (card uirc): token file fallback, connection advice, BUILD file parsing.
import 'dart:io';

import 'package:didle_ui/data/connection.dart';
import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/data/token.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('token file', () {
    late Directory d;
    setUp(() => d = Directory.systemTemp.createTempSync('rc_tok'));
    tearDown(() => d.deleteSync(recursive: true));

    test('env wins over the file; file is used when env is empty', () {
      File('${d.path}/t').writeAsStringSync('filetok\nignored\n');
      final env = {envTokenFile: '${d.path}/t'};
      expect(ClientEnv.fromEnv(env).token().reveal(), 'filetok');
      env[envToken] = 'envtok';
      expect(ClientEnv.fromEnv(env).token().reveal(), 'envtok');
    });

    test('a missing or empty file is no token, and the legacy name still wins over the file', () {
      expect(
        ClientEnv.fromEnv({envTokenFile: '${d.path}/none'}).token().isEmpty,
        isTrue,
      );
      File('${d.path}/t').writeAsStringSync('');
      expect(
        ClientEnv.fromEnv({envTokenFile: '${d.path}/t'}).token().isEmpty,
        isTrue,
      );
      File('${d.path}/t').writeAsStringSync('f');
      final e = ClientEnv.withLegacy({
        legacyEnvToken: 'old',
        envTokenFile: '${d.path}/t',
      });
      expect(e.token().reveal(), 'old');
    });

    test('the file is re-read on each call (token rotation after a 401)', () {
      final f = File('${d.path}/t')..writeAsStringSync('a');
      final e = ClientEnv.fromEnv({envTokenFile: f.path});
      expect(e.token().reveal(), 'a');
      f.writeAsStringSync('b');
      expect(e.token().reveal(), 'b');
    });

    test('default path is under the d.idle data dir', () {
      expect(
        tokenFilePath({'HOME': '/h'}),
        '/h/Library/Application Support/d.idle/ui-token',
      );
      expect(tokenFilePath({}), isNull);
    });
  });

  group('connection advice', () {
    test('unauthorized names the token sources and never a value', () {
      final a = adviceFor(
        ApiErrorKind.unauthorized,
        addr: defaultAddr,
        tokenSet: false,
      );
      expect(a.steps.join(' '), contains(envToken));
      expect(a.steps.join(' '), contains(envTokenFile));
    });
    test('offline on the default address points at d2bot --watch, not the dashboard port', () {
      final a = adviceFor(
        ApiErrorKind.offline,
        addr: defaultAddr,
        tokenSet: false,
      );
      expect(a.title, contains('8891'));
      expect(a.steps.join(' '), contains('d2bot --watch'));
      expect(
        adviceFor(null, addr: defaultAddr, tokenSet: true).steps,
        isNotEmpty,
      );
    });
    test('a remote address without a token asks for one', () {
      final a = adviceFor(
        ApiErrorKind.offline,
        addr: 'http://nas:8891',
        tokenSet: false,
      );
      expect(a.steps.join(' '), contains('needs a token'));
      expect(isLoopbackAddr('http://localhost:1'), isTrue);
      expect(isLoopbackAddr('http://nas:1'), isFalse);
    });
    test('every kind has advice', () {
      for (final k in ApiErrorKind.values) {
        expect(
          adviceFor(k, addr: defaultAddr, tokenSet: true).steps,
          isNotEmpty,
        );
      }
    });
  });

  group('about', () {
    test('parses a BUILD file', () {
      final a = AboutInfo.parse(
        'version=0.1.8\ncommit=0123456789abcdef\ndate=2026-12-13\nstamp=sha256:ab\n',
      );
      expect(a.known, isTrue);
      expect(a.line, 'd.idle window 0.1.8 (012345678)');
    });
    test('outside a bundle it says development build', () {
      expect(
        AboutInfo.load(executable: '/nonexistent/x/y').line,
        contains('development'),
      );
    });
  });
}
