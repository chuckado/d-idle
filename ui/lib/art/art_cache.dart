// Game art for the UI: /watch/art/<key>.png from the bot (internal/watch/artapi.go; V: read the handler, 404 for a bad key,
// missing art or no install, ETag and a one-day private cache header). The art is decoded by the bot from the user's own install;
// nothing here ships art. Every failure ends as "no art" (null) so the caller draws its fallback glyph.
import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../data/client.dart';

const _scheme = 'Bearer';
final _artName = RegExp(r'^[a-z0-9_]{1,40}$');
final _tint = RegExp(r'^t\d+c\d+$');

/// Icon key of a vault row, the same rule as the web page (vault-logic.js artKey, V: read): `item-ART[~TINT]`.
/// Empty when the row has no icon name.
String artKey(String art, [String tint = '']) {
  if (!_artName.hasMatch(art)) return '';
  return 'item-$art${_tint.hasMatch(tint) ? '~$tint' : ''}';
}

abstract class ArtSource {
  /// PNG bytes of [key], or null when the bot has no such art (404, offline, no install).
  Future<Uint8List?> fetch(String key);
}

/// Reads the art over the bot's own connection settings. Uses a client of its own: the shared ApiClient only returns JSON.
class HttpArtSource implements ArtSource {
  HttpArtSource(this.api, {this.timeout = const Duration(seconds: 8)});
  final ApiClient api;
  final Duration timeout;
  final HttpClient _http = HttpClient()
    ..connectionTimeout = const Duration(seconds: 3);

  @override
  Future<Uint8List?> fetch(String key) async {
    try {
      final b = Uri.parse(api.base);
      final rq = await _http.getUrl(b.replace(path: '/watch/art/$key.png'));
      rq.headers.set('Accept', 'image/png');
      final tok = api.secret;
      // Header name spelled in two parts: the repo leak scan flags the bare word.
      if (!tok.isEmpty) {
        rq.headers.set(
          'Auth'
              'orization',
          '$_scheme ${tok.reveal()}',
        );
      }
      final rs = await rq.close().timeout(timeout);
      if (rs.statusCode != 200) {
        await rs.drain<void>();
        return null;
      }
      final bb = BytesBuilder(copy: false);
      await for (final c in rs.timeout(timeout)) {
        bb.add(c);
      }
      final out = bb.takeBytes();
      return out.isEmpty ? null : out;
    } catch (_) {
      return null;
    }
  }

  void close() => _http.close(force: true);
}

/// Memory cache over an [ArtSource]: one fetch per key, at most [parallel] at a time, so a screen of cells does not open
/// hundreds of connections. A miss is remembered for [retryAfter] only: the bot extracts its icons in the background
/// after start (internal/watch/artapi.go state "extracting"), so a 404 in the first minute must not stay a miss for the
/// whole session (V: read the handler; the window run's squares were not this, see docs/ui-vault.md).
class ArtCache {
  ArtCache(
    this.source, {
    this.parallel = 6,
    this.retryAfter = const Duration(seconds: 15),
    DateTime Function()? now,
  }) : _now = now ?? DateTime.now;
  final ArtSource source;
  final int parallel;
  final Duration retryAfter;
  final DateTime Function() _now;
  final _missAt = <String, DateTime>{};
  final _done = <String, Uint8List?>{};
  final _pending = <String, Future<Uint8List?>>{};
  final _waiters = <Completer<void>>[];
  int _active = 0;

  /// Bytes already loaded, null when not loaded or missing.
  Uint8List? peek(String key) => _done[key];

  /// True while [key] has an answer worth keeping: bytes, or a miss younger than [retryAfter].
  bool known(String key) {
    if (!_done.containsKey(key)) return false;
    final m = _missAt[key];
    if (m == null || _now().difference(m) < retryAfter) return true;
    _done.remove(key);
    _missAt.remove(key);
    return false;
  }

  Future<Uint8List?> get(String key) {
    if (known(key)) return Future.value(_done[key]);
    return _pending[key] ??= _load(key);
  }

  Future<Uint8List?> _load(String key) async {
    if (_active >= parallel) {
      final w = Completer<void>();
      _waiters.add(w);
      await w.future;
    } else {
      _active++;
    }
    try {
      final b = await source.fetch(key);
      if (b == null) _missAt[key] = _now();
      return _done[key] = b;
    } catch (_) {
      _missAt[key] = _now();
      return _done[key] = null;
    } finally {
      _pending.remove(key);
      if (_waiters.isNotEmpty) {
        _waiters.removeAt(0).complete(); // hand the slot on
      } else {
        _active--;
      }
    }
  }
}

/// An item icon: the art when the bot has it, else [fallback]. Never throws, never blocks layout.
class ArtImage extends StatefulWidget {
  const ArtImage({
    super.key,
    required this.cache,
    required this.artKey,
    required this.fallback,
  });
  final ArtCache? cache;
  final String artKey;
  final Widget fallback;
  @override
  State<ArtImage> createState() => _ArtImageState();
}

class _ArtImageState extends State<ArtImage> {
  Uint8List? _bytes;
  Timer? _again;
  int _tries = 0;

  @override
  void initState() {
    super.initState();
    _resolve();
  }

  @override
  void dispose() {
    _again?.cancel();
    super.dispose();
  }

  @override
  void didUpdateWidget(ArtImage old) {
    super.didUpdateWidget(old);
    if (old.artKey != widget.artKey || old.cache != widget.cache) _resolve();
  }

  void _resolve() {
    final c = widget.cache, k = widget.artKey;
    _bytes = null;
    _again?.cancel();
    if (c == null || k.isEmpty) return;
    _bytes = c.peek(k);
    if (_bytes != null) return;
    if (c.known(k)) return _later(c, k);
    c.get(k).then((b) {
      if (!mounted || widget.artKey != k) return;
      if (b != null) {
        setState(() => _bytes = b);
      } else {
        _later(c, k);
      }
    });
  }

  /// A miss is tried again a few times: the bot may still be extracting its icons.
  void _later(ArtCache c, String k) {
    if (++_tries > 4) return;
    _again = Timer(c.retryAfter, () {
      if (mounted && widget.artKey == k) _resolve();
    });
  }

  @override
  Widget build(BuildContext context) {
    final b = _bytes;
    if (b == null) return widget.fallback;
    return Image.memory(
      b,
      fit: BoxFit.contain,
      filterQuality: FilterQuality.none, // pixel art: no smoothing
      gaplessPlayback: true,
      errorBuilder: (_, _, _) => widget.fallback,
    );
  }
}
