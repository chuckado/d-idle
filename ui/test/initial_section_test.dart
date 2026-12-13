// The start-up section option (DIDLE_INITIAL_SECTION): every section id parses, anything else gives the default and a log line.
import 'package:didle_ui/panels/shell.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('every section id is accepted as is', () {
    for (final s in sections) {
      final logs = <String>[];
      expect(parseInitialSection(s.id, log: logs.add), s.id);
      expect(logs, isEmpty);
    }
  });

  test('case and spaces are forgiven', () {
    expect(parseInitialSection('  Quests '), 'quests');
  });

  test('null and empty give the default silently', () {
    final logs = <String>[];
    expect(parseInitialSection(null, log: logs.add), sections.first.id);
    expect(parseInitialSection('', log: logs.add), sections.first.id);
    expect(logs, isEmpty);
  });

  test('an unknown name gives the default and is logged with the name', () {
    final logs = <String>[];
    expect(parseInitialSection('bogus', log: logs.add), sections.first.id);
    expect(logs, hasLength(1));
    expect(logs.single, contains('bogus'));
    expect(logs.single, contains('quests'));
  });
}
