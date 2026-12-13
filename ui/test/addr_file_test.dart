// The ui-addr file: first line, bare host:port accepted, re-read on every request, env address wins.
import 'dart:io';

import 'package:didle_ui/data/addr_file.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/token.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  late Directory d;
  setUp(() => d = Directory.systemTemp.createTempSync('addr_file'));
  tearDown(() => d.deleteSync(recursive: true));

  test('default path sits beside the token file', () {
    expect(
      addrFilePath({'HOME': '/h'}),
      '/h/Library/Application Support/d.idle/ui-addr',
    );
    expect(addrFilePath({envTokenFile: '/x/y/ui-token'}), '/x/y/ui-addr');
    expect(addrFilePath({envAddrFile: '/z/a'}), '/z/a');
    expect(addrFilePath({}), isNull);
  });

  test('reads the first line; bare host:port gets http://', () {
    final f = File('${d.path}/ui-addr');
    f.writeAsStringSync('127.0.0.1:41234\nignored\n');
    expect(readAddrFile(f.path), 'http://127.0.0.1:41234');
    f.writeAsStringSync('http://127.0.0.1:5/\n');
    expect(readAddrFile(f.path), 'http://127.0.0.1:5');
  });

  test('missing, empty or malformed is no address', () {
    expect(readAddrFile('${d.path}/none'), '');
    expect(readAddrFile(null), '');
    final f = File('${d.path}/ui-addr')..writeAsStringSync('');
    expect(readAddrFile(f.path), '');
    f.writeAsStringSync('not an address\n');
    expect(readAddrFile(f.path), '');
    f.writeAsStringSync('ftp://x:1\n');
    expect(readAddrFile(f.path), '');
  });

  test(
    'the file is used when no env address is set, and re-read each time',
    () {
      final f = File('${d.path}/ui-addr')..writeAsStringSync('127.0.0.1:1');
      final e = ClientEnv.fromEnv({envAddrFile: f.path});
      final api = ApiClient(e.addr, addrSource: e.addrSource);
      expect(api.base, 'http://127.0.0.1:1');
      f.writeAsStringSync('127.0.0.1:2');
      expect(api.base, 'http://127.0.0.1:2');
      f.deleteSync();
      expect(api.base, defaultAddr, reason: 'falls back to the default');
    },
  );

  test('an address in the environment wins over the file', () {
    final f = File('${d.path}/ui-addr')..writeAsStringSync('127.0.0.1:1');
    final e = ClientEnv.fromEnv({envAddrFile: f.path, envAddr: 'http://h:9'});
    expect(e.addrSource, isNull);
    expect(ApiClient(e.addr, addrSource: e.addrSource).base, 'http://h:9');
    final l = ClientEnv.withLegacy({
      envAddrFile: f.path,
      legacyEnvAddr: 'http://h:8',
    });
    expect(l.addrSource, isNull);
    expect(l.addr, 'http://h:8');
  });
}
