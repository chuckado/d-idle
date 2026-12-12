import 'package:flutter/widgets.dart';

import '../panels/live.dart';
import '../theme/tokens.dart';
import 'live_view_model.dart';

/// The Live view in a bare window. The one-line swap into the shell (HeroPanel -> LivePanel) belongs to the shell card.
class LiveApp extends StatelessWidget {
  const LiveApp({super.key, required this.tokens, required this.vm});
  final Tokens tokens;
  final LiveViewModel vm;

  @override
  Widget build(BuildContext context) => TokenScope(
    tokens: tokens,
    child: WidgetsApp(
      color: tokens.color('bg'),
      title: 'd.idle',
      debugShowCheckedModeBanner: false,
      pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
        settings: settings,
        pageBuilder: (c, _, _) => builder(c),
      ),
      builder: (c, _) => ColoredBox(
        color: tokens.color('bg'),
        child: Align(
          alignment: Alignment.topLeft,
          child: Padding(
            padding: EdgeInsets.all(tokens.space('x6')),
            child: LivePanel(vm: vm),
          ),
        ),
      ),
    ),
  );
}
