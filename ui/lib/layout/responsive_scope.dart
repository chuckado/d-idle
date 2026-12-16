// Density by window class plus the text scaler clamp (card uiresp7). Wrap the Shell in this (one line in app.dart,
// which is a hot file this card did not touch): it reads the window width once, swaps in the tight space tokens when the
// class or the user's choice says so, and clamps the OS text scale. Labels, order and terms are not touched.
import 'package:flutter/widgets.dart';

import '../theme/density.dart';
import '../theme/tokens.dart';
import 'window_class.dart';

/// OS text scale limits for content text. Opinion (research section 9: "clamp to 1.0 to 1.5 so cards do not break; test at
/// 1.5"); not a verified fact. Below 1.0 the 12 px small text gets hard to read; above 1.5 the fixed-width label columns
/// of Settings and the cards break.
const minTextScale = 1.0, maxTextScale = 1.5;

class ResponsiveScope extends StatelessWidget {
  const ResponsiveScope({super.key, required this.pref, required this.child});
  final DensityPref pref;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final mq = MediaQuery.of(context);
    final scaler = mq.textScaler.clamp(
      minScaleFactor: minTextScale,
      maxScaleFactor: maxTextScale,
    );
    return MediaQuery(
      data: mq.copyWith(textScaler: scaler),
      child: DensityPrefScope(
        pref: pref,
        child: LayoutBuilder(
          builder: (c, box) => ListenableBuilder(
            listenable: pref,
            builder: (c, _) {
              final t = TokenScope.of(c);
              final tight = useCompactSpace(
                pref.choice,
                WindowClass.of(box.maxWidth),
              );
              return TokenScope(tokens: tight ? t.compact : t, child: child);
            },
          ),
        ),
      ),
    );
  }
}
