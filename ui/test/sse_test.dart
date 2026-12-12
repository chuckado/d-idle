import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:didle_ui/data/sse.dart';
import 'package:flutter_test/flutter_test.dart';

List<SseEvent> feed(List<String> chunks) {
  final p = SseParser();
  return [for (final c in chunks) ...p.add(c)];
}

void main() {
  group('SseParser', () {
    final cases = <String, (List<String>, List<List<String>>)>{
      'plain event': (
        ['event: change\ndata: {"seq":1}\n\n'],
        [
          ['change', '{"seq":1}', ''],
        ],
      ),
      'CRLF': (
        ['event: change\r\ndata: x\r\n\r\n'],
        [
          ['change', 'x', ''],
        ],
      ),
      'lone CR': (
        ['event: a\rdata: x\r\r'],
        [
          ['a', 'x', ''],
        ],
      ),
      'CRLF split between chunks': (
        ['event: a\r', '\ndata: x\r', '\n\r', '\n'],
        [
          ['a', 'x', ''],
        ],
      ),
      'multi-line data': (
        ['data: a\ndata: b\ndata\n\n'],
        [
          ['message', 'a\nb\n', ''],
        ],
      ),
      'comment ignored': (
        [': keepalive\n\nevent: a\n: note\ndata: x\n\n'],
        [
          ['a', 'x', ''],
        ],
      ),
      'partial chunks': (
        ['eve', 'nt: chang', 'e\nda', 'ta: 7\nid: 7\n', '\n'],
        [
          ['change', '7', '7'],
        ],
      ),
      'no space after colon': (
        ['data:x\n\n'],
        [
          ['message', 'x', ''],
        ],
      ),
      'one leading space only': (
        ['data:  x\n\n'],
        [
          ['message', ' x', ''],
        ],
      ),
      'blank line without data is no event': (
        ['event: a\n\n'],
        <List<String>>[],
      ),
      'BOM': (
        ['﻿data: x\n\n'],
        [
          ['message', 'x', ''],
        ],
      ),
      'two events one chunk': (
        ['data: 1\n\ndata: 2\n\n'],
        [
          ['message', '1', ''],
          ['message', '2', ''],
        ],
      ),
    };
    cases.forEach((name, c) {
      test(name, () {
        final got = [
          for (final e in feed(c.$1)) [e.event, e.data, e.id],
        ];
        expect(got, c.$2);
      });
    });

    test('retry and last id are remembered', () {
      final p = SseParser()..add('retry: 2000\nid: 9\ndata: x\n\n');
      expect(p.retry, const Duration(milliseconds: 2000));
      expect(p.lastId, '9');
      p.add('retry: abc\n\n');
      expect(p.retry, const Duration(milliseconds: 2000));
    });
  });

  group('backoff', () {
    test('doubles, caps and adds jitter', () {
      Duration b(int a, double r) => backoff(
        a,
        base: const Duration(seconds: 1),
        cap: const Duration(seconds: 8),
        roll: r,
      );
      expect(b(1, 0), const Duration(seconds: 1));
      expect(b(2, 0), const Duration(seconds: 2));
      expect(b(3, 0), const Duration(seconds: 4));
      expect(b(9, 0), const Duration(seconds: 8));
      expect(b(1, 1), const Duration(milliseconds: 1500));
      expect(b(9, 1), const Duration(seconds: 12));
    });
  });

  group('reconnectingEvents', () {
    String hello(int s) => 'retry: 2000\nevent: hello\ndata: {"seq":$s}\n\n';
    String change(int s) =>
        'event: change\nid: $s\ndata: {"schema":"watch.event/1","seq":$s,"topics":["hero","glance"]}\n\n';

    test(
      'reconnects with the cursor, detects a gap, signals the wait',
      () async {
        final ids = <String?>[];
        final conns = <StreamController<List<int>>>[];
        final waits = <Duration>[];
        final stream = reconnectingEvents(
          (id) {
            ids.add(id);
            final c = StreamController<List<int>>();
            conns.add(c);
            return c.stream;
          },
          random: _Fixed(0),
          sleep: (d) async {
            waits.add(d);
          },
        );
        final got = <SseSignal>[];
        final sub = stream.listen(got.add);
        await _until(() => conns.length == 1);
        conns[0].add(utf8.encode(hello(5) + change(6)));
        await _until(() => got.length == 2);
        expect((got[0] as SseHello).gap, isFalse);
        expect((got[1] as SseChange).topics, ['hero', 'glance']);
        await conns[0].close(); // server restart
        await _until(() => conns.length == 2);
        expect(ids, [null, '6']); // resumed from the cursor
        expect(
          waits.single,
          const Duration(seconds: 2),
        ); // the server's retry: 2000 is the base
        expect(got.whereType<SseReconnecting>(), hasLength(1));
        conns[1].add(utf8.encode(hello(9)));
        await _until(() => got.whereType<SseHello>().length == 2);
        expect(
          (got.whereType<SseHello>().last).gap,
          isTrue,
        ); // 7 and 8 were missed
        await sub.cancel();
      },
    );

    test('a hello with the same seq is no gap', () async {
      final conns = <StreamController<List<int>>>[];
      final got = <SseSignal>[];
      final sub = reconnectingEvents(
        (id) {
          final c = StreamController<List<int>>();
          conns.add(c);
          return c.stream;
        },
        random: _Fixed(0),
        sleep: (_) async {},
      ).listen(got.add);
      await _until(() => conns.length == 1);
      conns[0].add(utf8.encode(hello(3)));
      await conns[0].close();
      await _until(() => conns.length == 2);
      conns[1].add(utf8.encode(hello(3)));
      await _until(() => got.whereType<SseHello>().length == 2);
      expect(got.whereType<SseHello>().last.gap, isFalse);
      await sub.cancel();
    });

    test(
      'backoff grows across failed connects and resets after data',
      () async {
        var n = 0;
        final waits = <Duration>[];
        final conns = <StreamController<List<int>>>[];
        final sub = reconnectingEvents(
          (id) {
            n++;
            final c = StreamController<List<int>>();
            conns.add(c);
            if (n <= 3) {
              scheduleMicrotask(() => c.addError(StateError('refused')));
            }
            return c.stream;
          },
          random: _Fixed(0),
          sleep: (d) async => waits.add(d),
        ).listen((_) {});
        await _until(() => conns.length == 4);
        expect(waits.take(3), [
          const Duration(seconds: 1),
          const Duration(seconds: 2),
          const Duration(seconds: 4),
        ]);
        conns[3].add(utf8.encode(hello(1)));
        await Future<void>.delayed(const Duration(milliseconds: 20));
        await conns[3].close();
        await _until(() => waits.length == 4);
        expect(waits[3], const Duration(seconds: 2)); // reset by the hello
        await sub.cancel();
      },
    );

    test('cancel closes the connection and stops retrying', () async {
      var opened = 0, cancelled = 0;
      late StreamController<List<int>> c;
      final stream = reconnectingEvents((id) {
        opened++;
        c = StreamController<List<int>>(onCancel: () => cancelled++);
        return c.stream;
      }, random: _Fixed(0));
      final sub = stream.listen((_) {});
      await _until(() => opened == 1);
      await sub.cancel();
      expect(cancelled, 1);
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(opened, 1);
    });

    test('cancel during the backoff sleep stops at once', () async {
      var opened = 0;
      final sub = reconnectingEvents(
        (id) {
          opened++;
          return Stream<List<int>>.error(StateError('x'));
        },
        base: const Duration(hours: 1),
        random: _Fixed(0),
      ).listen((_) {});
      await _until(() => opened == 1);
      await Future<void>.delayed(const Duration(milliseconds: 20));
      await sub.cancel();
      await Future<void>.delayed(const Duration(milliseconds: 20));
      expect(opened, 1);
    });

    test('without a server retry the base is the default 1 s', () async {
      final waits = <Duration>[];
      var n = 0;
      final sub = reconnectingEvents(
        (_) {
          n++;
          return Stream<List<int>>.error(StateError('refused'));
        },
        random: _Fixed(0),
        sleep: (d) async {
          waits.add(d);
          await Future<void>.delayed(const Duration(milliseconds: 1));
        },
      ).listen((_) {});
      await _until(() => n >= 2);
      expect(waits.first, const Duration(seconds: 1));
      await sub.cancel();
    });

    test('unknown events are ignored', () async {
      final c = StreamController<List<int>>();
      final got = <SseSignal>[];
      final sub = reconnectingEvents(
        (_) => c.stream,
        random: _Fixed(0),
      ).listen(got.add);
      c.add(utf8.encode('event: future\ndata: {}\n\n${change(2)}'));
      await _until(() => got.isNotEmpty);
      expect(got.single, isA<SseChange>());
      await sub.cancel();
    });
  });
}

class _Fixed implements Random {
  _Fixed(this.v);
  final double v;
  @override
  double nextDouble() => v;
  @override
  int nextInt(int max) => 0;
  @override
  bool nextBool() => false;
}

Future<void> _until(bool Function() ok) async {
  for (var i = 0; i < 200 && !ok(); i++) {
    await Future<void>.delayed(const Duration(milliseconds: 10));
  }
  expect(ok(), isTrue);
}
