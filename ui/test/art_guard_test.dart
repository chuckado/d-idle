// Guard for the art rule (docs/ui-rc.md "Design principle: game look", docs/research/ui-game-art-source-2026-12-16.md):
// art from the game files is read at runtime from the user's own install into a local cache, never held in the repo.
// Already forbidden elsewhere, not repeated here: tools/ci/check.sh rejects .dc6 .dcc .dt1 .mpq .d2s anywhere in the
// tree and art images under internal/watch/web, */web/art and */cache/art; internal/art/guard_test.go is the Go twin.
// Added here (the ui-specific gap): the other game container types (.pl2 .dat .d2) inside ui/, any raster image under
// ui/assets or ui/lib, an assets list in pubspec.yaml that grows beyond fonts/shaders/tokens, and a golden test that
// builds its ArtCache over the real network source instead of a fake. No game bytes anywhere: this file reads names only.
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// Directories under ui/ that are generated, vendored or not ours to police (third_party is the vendored plugin).
const _skipDirs = {
  'build',
  '.dart_tool',
  '.git',
  'third_party',
  'ios',
  'android',
  'macos',
  'linux',
  'windows',
};

/// Game container and art extensions; never allowed anywhere under ui/ (case-insensitive).
const _gameExt = {'.dc6', '.dcc', '.dt1', '.mpq', '.pl2', '.dat', '.d2'};

const _imageExt = {'.png', '.jpg', '.jpeg', '.gif', '.webp', '.bmp'};

/// Raster images allowed under ui/assets or ui/lib. Empty today: the d.idle app icon lives in the platform runner
/// (linux/runner/icon.png, macos/ AppIcon, both skipped as generated) and the goldens under test/goldens are test output.
const _imageAllow = <String>{};

/// Directories pubspec.yaml may list under flutter: assets/fonts/shaders (prefix match on the declared path).
/// assets/tokens.json and assets/fonts/ (the OFL licence text and IBM Plex Sans), assets/shaders/ (glow.frag).
const _assetDirAllow = [
  'assets/tokens.json',
  'assets/fonts/',
  'assets/shaders/',
];

/// Golden test files that may name HttpArtSource. vault_tabs_test points it at an in-process fake bot to test the
/// header and the 404 retry; its golden cells use _MapArt (generated PNGs), never this source.
const _httpArtAllow = {'vault_tabs_test.dart'};

Directory _uiRoot() {
  var d = Directory.current;
  for (var i = 0; i < 4; i++) {
    if (File('${d.path}/pubspec.yaml').existsSync() &&
        Directory('${d.path}/test').existsSync()) {
      return d;
    }
    d = d.parent;
  }
  throw StateError(
    'ui root (pubspec.yaml + test/) not found from ${Directory.current.path}',
  );
}

String _rel(Directory root, FileSystemEntity e) =>
    e.path.substring(root.path.length + 1).replaceAll('\\', '/');

String _ext(String path) {
  final base = path.split('/').last;
  final i = base.lastIndexOf('.');
  return i <= 0 ? '' : base.substring(i).toLowerCase();
}

Iterable<File> _files(Directory root) sync* {
  for (final e in root.listSync(followLinks: false)) {
    final name = e.path.split(Platform.pathSeparator).last;
    if (e is Directory) {
      // Only the top level of ui/ has platform runner dirs; nested dirs of those names are not special.
      final top = e.parent.path == root.path;
      if (top && _skipDirs.contains(name)) {
        continue;
      }
      if (!top && (name == 'build' || name == '.dart_tool')) {
        continue;
      }
      yield* _files(e);
    } else if (e is File) {
      yield e;
    }
  }
}

/// Violations for a file listing and pubspec text; pure so the planted-violation cases below can run without disk.
List<String> checkPaths(Iterable<String> relPaths) {
  final out = <String>[];
  for (final p in relPaths) {
    final x = _ext(p);
    if (_gameExt.contains(x)) {
      out.add('game art/container file in ui/: $p');
    } else if (_imageExt.contains(x) &&
        (p.startsWith('assets/') || p.startsWith('lib/')) &&
        !_imageAllow.contains(p)) {
      out.add('image under ui/assets or ui/lib outside the allowlist: $p');
    }
  }
  return out;
}

List<String> checkPubspecAssets(String pubspec) {
  final out = <String>[];
  for (final m in RegExp(
    r'^\s*-?\s*(?:asset:\s*)?(assets/[^\s#]+|[^\s#]*\.(?:png|jpg|jpeg|gif|webp|dat|dc6|dt1|mpq))\s*$',
    multiLine: true,
  ).allMatches(pubspec)) {
    final path = m.group(1)!;
    if (!_assetDirAllow.any((a) => path == a || path.startsWith(a))) {
      out.add('pubspec.yaml asset outside the allowed directories: $path');
    }
  }
  return out;
}

/// Golden test sources that build an art source of the real network kind.
List<String> checkGoldenSource(String name, String src) {
  if (_httpArtAllow.contains(name)) return const [];
  if (RegExp(r'\bHttpArtSource\b').hasMatch(src)) {
    return [
      'golden test $name uses HttpArtSource; use a fake ArtSource (see art_test.dart _Fake)',
    ];
  }
  return const [];
}

bool _isGoldenTest(String name, String src) =>
    name.contains('golden') ||
    src.contains('golden_guard.dart') ||
    src.contains('matchesGoldenFile');

void main() {
  final root = _uiRoot();

  test('ui/ holds no game art, container files or stray images', () {
    final rels = _files(root).map((f) => _rel(root, f)).toList();
    expect(rels, isNotEmpty);
    expect(checkPaths(rels), isEmpty);
  });

  test('pubspec.yaml lists assets only from fonts, shaders and tokens', () {
    final text = File('${root.path}/pubspec.yaml').readAsStringSync();
    expect(checkPubspecAssets(text), isEmpty);
  });

  test('golden tests build no ArtCache over the real network source', () {
    final bad = <String>[];
    var goldens = 0;
    for (final f in Directory('${root.path}/test').listSync()) {
      if (f is! File || !f.path.endsWith('.dart')) continue;
      final name = f.path.split(Platform.pathSeparator).last;
      if (name == 'art_guard_test.dart') continue;
      final src = f.readAsStringSync();
      if (!_isGoldenTest(name, src)) continue;
      goldens++;
      bad.addAll(checkGoldenSource(name, src));
    }
    expect(goldens, greaterThan(0));
    expect(bad, isEmpty);
  });

  test('the guard catches planted violations', () {
    expect(checkPaths(['lib/art/x.DC6']), hasLength(1));
    expect(
      checkPaths(['tools/y.mpq', 'test/z.pl2', 'test/q.dat']),
      hasLength(3),
    );
    expect(checkPaths(['assets/icon.png']), hasLength(1));
    expect(checkPaths(['lib/art/sprite.png']), hasLength(1));
    expect(
      checkPaths(['test/goldens/linux/a.png', 'assets/tokens.json']),
      isEmpty,
    );
    expect(
      checkPubspecAssets('flutter:\n  assets:\n    - assets/art/\n'),
      hasLength(1),
    );
    expect(
      checkPubspecAssets(
        'flutter:\n  assets:\n    - assets/tokens.json\n    - assets/fonts/OFL-IBMPlexSans.txt\n',
      ),
      isEmpty,
    );
    expect(
      checkGoldenSource('x_golden_test.dart', 'final s = HttpArtSource(api);'),
      hasLength(1),
    );
    expect(
      checkGoldenSource('x_golden_test.dart', 'ArtCache(_Fake())'),
      isEmpty,
    );
  });
}
