// One read-only GET model: loads a path, re-loads (debounced) when the stream names one of [topics]. Never throws.
// The sections Hero (loadout, codex), Characters and Orders use it; their parsers live next to their models.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/session.dart';

enum ReadState { loading, ok, error }

class ReadModel<T> extends ChangeNotifier {
  ReadModel(
    this.api, {
    this.session,
    required this.path,
    required this.topics,
    required this.parse,
  });
  final ApiClient? api;
  final Session? session;
  final String path;

  /// Stream topics that trigger a re-read; the bot has no topic of its own for these views, `glance` is the catch-all (S).
  final Set<String> topics;
  final T Function(Map<String, dynamic>) parse;
  ReadState state = ReadState.loading;
  String error = '';
  T? view;
  StreamSubscription<Change>? _sub;
  Timer? _debounce;

  @visibleForTesting
  void seed(T v) {
    view = v;
    state = ReadState.ok;
    notifyListeners();
  }

  Future<void> run() async {
    _sub = session?.changes.listen((c) {
      if (!topics.any(c.has)) return;
      _debounce?.cancel();
      _debounce = Timer(const Duration(milliseconds: 300), load);
    });
    await load();
  }

  Future<void> load() async {
    try {
      seed(parse(await api!.getJson(path)));
    } catch (e) {
      if (view == null) {
        error = '$e';
        state = ReadState.error;
        notifyListeners();
      }
    }
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _sub?.cancel();
    super.dispose();
  }
}
