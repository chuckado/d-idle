// ignore_for_file: avoid_print
// Tripwire probe 1, framework half (card tripprobe). Simulates what the macOS embedder sends over the text-input channel
// (no real IME, no real keyboard: those need the checklist in docs/research/flutter-tripwire-probes-2026-12-11.md).
import 'dart:io';

import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/probe/probe_app.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

final mac = TargetPlatformVariant.only(TargetPlatform.macOS);

void main() {
  late TextEditingController c;
  Future<void> pump(WidgetTester t) async {
    c = TextEditingController();
    addTearDown(c.dispose);
    final b = EffectsBudget();
    addTearDown(b.dispose);
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: WidgetsApp(
          color: const Color(0xFF000000),
          pageRouteBuilder: <T>(s, bu) =>
              PageRouteBuilder<T>(settings: s, pageBuilder: (x, _, _) => bu(x)),
          builder: (x, _) => EffectsScope(
            budget: b,
            child: Center(child: ProbeField(controller: c)),
          ),
        ),
      ),
    );
    await t.pump();
  }

  Future<void> key(
    WidgetTester t,
    LogicalKeyboardKey k, {
    bool meta = false,
    bool alt = false,
    bool shift = false,
  }) async {
    if (meta) await t.sendKeyDownEvent(LogicalKeyboardKey.metaLeft);
    if (alt) await t.sendKeyDownEvent(LogicalKeyboardKey.altLeft);
    if (shift) await t.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
    await t.sendKeyEvent(k);
    if (shift) await t.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
    if (alt) await t.sendKeyUpEvent(LogicalKeyboardKey.altLeft);
    if (meta) await t.sendKeyUpEvent(LogicalKeyboardKey.metaLeft);
    await t.pump();
  }

  testWidgets('typing, emoji, 1000 chars lose nothing', (t) async {
    await pump(t);
    await t.showKeyboard(find.byKey(const ValueKey('probe-field')));
    await t.enterText(
      find.byKey(const ValueKey('probe-field')),
      'héllo wörld \u{1F600}\u{1F468}‍\u{1F469}‍\u{1F467}',
    );
    expect(c.text.runes.length, 'héllo wörld '.length + 1 + 5);
    final s = List.generate(
      1000,
      (i) => String.fromCharCode(97 + i % 26),
    ).join();
    await t.enterText(find.byKey(const ValueKey('probe-field')), s);
    expect(c.text, s);
  }, variant: mac);

  testWidgets('IME composition: composing range set, then committed', (
    t,
  ) async {
    await pump(t);
    await t.showKeyboard(find.byKey(const ValueKey('probe-field')));
    // what the macOS embedder sends for pinyin "ni" then commit of the candidate
    t.testTextInput.updateEditingValue(
      const TextEditingValue(
        text: 'ni',
        selection: TextSelection.collapsed(offset: 2),
        composing: TextRange(start: 0, end: 2),
      ),
    );
    await t.pump();
    expect(c.value.composing, const TextRange(start: 0, end: 2));
    t.testTextInput.updateEditingValue(
      const TextEditingValue(
        text: '你',
        selection: TextSelection.collapsed(offset: 1),
      ),
    );
    await t.pump();
    expect(c.text, '你');
    expect(c.value.composing, TextRange.empty);
  }, variant: mac);

  testWidgets('Cmd+A, Cmd+C, Cmd+X, Cmd+V, Cmd+Z', (t) async {
    await pump(t);
    final f = find.byKey(const ValueKey('probe-field'));
    await t.showKeyboard(f);
    await t.enterText(f, 'one two');
    await key(t, LogicalKeyboardKey.keyA, meta: true);
    expect(c.selection, const TextSelection(baseOffset: 0, extentOffset: 7));
    String? clip;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          clip = (call.arguments as Map)['text'] as String;
        }
        if (call.method == 'Clipboard.getData') {
          return <String, dynamic>{'text': clip ?? 'pasted\nline2'};
        }
        return null;
      },
    );
    addTearDown(
      () => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        SystemChannels.platform,
        null,
      ),
    );
    await key(t, LogicalKeyboardKey.keyC, meta: true);
    expect(clip, 'one two');
    await key(t, LogicalKeyboardKey.keyX, meta: true);
    expect(c.text, '');
    await key(t, LogicalKeyboardKey.keyV, meta: true);
    await t.pump();
    expect(c.text, 'one two');
    clip = null; // now the fake clipboard returns the multi-line text
    await key(t, LogicalKeyboardKey.keyV, meta: true);
    expect(c.text, 'one twopasted\nline2');
  }, variant: mac);

  testWidgets('Option+Left word jump, Cmd+Left line start, shift-select', (
    t,
  ) async {
    await pump(t);
    final f = find.byKey(const ValueKey('probe-field'));
    await t.showKeyboard(f);
    await t.enterText(f, 'alpha beta gamma');
    print('PROBE sel after enterText ${c.selection}');
    await key(t, LogicalKeyboardKey.arrowLeft);
    print('PROBE plain left ${c.selection.baseOffset}');
    await key(t, LogicalKeyboardKey.arrowLeft, alt: true);
    print('PROBE alt left ${c.selection.baseOffset}');
    expect(c.selection.baseOffset, 11);
    await key(t, LogicalKeyboardKey.arrowLeft, meta: true);
    expect(c.selection.baseOffset, 0);
    await key(t, LogicalKeyboardKey.arrowRight, alt: true, shift: true);
    expect(c.selection, const TextSelection(baseOffset: 0, extentOffset: 5));
  }, variant: mac);

  testWidgets('Cmd+Z undo is bound for EditableText', (t) async {
    await pump(t);
    final f = find.byKey(const ValueKey('probe-field'));
    await t.showKeyboard(f);
    await t.enterText(f, 'abc');
    await t.pump(const Duration(seconds: 1));
    await t.enterText(f, 'abcdef');
    await t.pump(const Duration(seconds: 1));
    await key(t, LogicalKeyboardKey.keyZ, meta: true);
    expect(c.text.length, lessThan(6), reason: 'undo did nothing');
  }, variant: mac);
}
