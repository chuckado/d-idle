// Entry point of the Live view: flutter build macos -t lib/live/live_main.dart. Env as main.dart plus D2_QUESTS_REF (fixture
// viewer only: the page URL whose ?quests= variant the fake server answers).
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../data/client.dart';
import '../data/token.dart';
import '../shot.dart';
import '../state/live_model.dart';
import '../theme/tokens.dart';
import 'live_api.dart';
import 'live_app.dart';
import 'live_view_model.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final env = Platform.environment;
  final tokens = Tokens.parse(
    await rootBundle.loadString('assets/tokens.json'),
  );
  final client = ApiClient(
    env['D2_API'] ?? defaultAddr,
    token: env['D2_TOKEN'] ?? '',
  );
  final base = LiveModel(client);
  final vm = LiveViewModel(
    base,
    HttpLiveApi(client, questsReferer: env['D2_QUESTS_REF'] ?? ''),
  );
  final out = env['SHOT_OUT'];
  runApp(
    RepaintBoundary(
      key: shotKey,
      child: LiveApp(tokens: tokens, vm: vm),
    ),
  );
  if (out != null && out.isNotEmpty) shootLive(vm, out);
  base.run();
}

/// Like shootWhenReady, but also waits for the feed and the quest board.
void shootLive(LiveViewModel vm, String path) {
  void check() async {
    if (vm.base.hero == null ||
        vm.board == null && vm.boardError.isEmpty ||
        vm.feed.isEmpty && vm.feedError.isEmpty) {
      return;
    }
    vm.removeListener(check);
    await WidgetsBinding.instance.endOfFrame;
    await WidgetsBinding.instance.endOfFrame;
    await shoot(path);
    exit(0);
  }

  vm.addListener(check);
}
