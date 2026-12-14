// Pieces both video panels draw (MJPEG in video_panel.dart, H.264 in h264_panel.dart): the plain-words note, the
// "Reconnecting" chip and the info overlay. Moved out of video_panel.dart unchanged so the two panels cannot drift apart.
import 'package:flutter/widgets.dart';

import '../live_view/overlay.dart';
import '../theme/tokens.dart';

Widget videoNote(Tokens t, String msg) => Semantics(
  liveRegion: true,
  label: msg,
  child: ExcludeSemantics(
    child: Text(
      msg,
      textAlign: TextAlign.center,
      style: TextStyle(color: t.color('textDim'), fontSize: t.type('small')),
    ),
  ),
);

Widget videoChip(Tokens t, String text) => Container(
  margin: EdgeInsets.all(t.space('x2')),
  padding: EdgeInsets.symmetric(
    horizontal: t.space('x2'),
    vertical: t.space('x1'),
  ),
  decoration: BoxDecoration(
    color: t.color('inset').withValues(alpha: 0.85),
    borderRadius: BorderRadius.circular(t.radius('sm')),
  ),
  child: Semantics(
    liveRegion: true,
    label: text,
    child: ExcludeSemantics(
      child: Text(
        text,
        style: TextStyle(color: t.color('warn'), fontSize: t.type('small')),
      ),
    ),
  ),
);

/// The character line and activity over the picture (live_view/overlay.dart); empty without a [LiveOverlayScope].
Widget videoInfoOverlay(BuildContext context, Tokens t) {
  final o = LiveOverlayScope.of(context);
  if (o == null) return const SizedBox.shrink();
  final small = TextStyle(color: t.color('text'), fontSize: t.type('small'));
  return Align(
    alignment: Alignment.bottomLeft,
    child: Container(
      key: const ValueKey('video-overlay'),
      width: double.infinity,
      padding: EdgeInsets.all(t.space('x2')),
      color: t.color('inset').withValues(alpha: 0.72),
      child: ExcludeSemantics(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '${o.name}  ${o.line}',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: small.copyWith(color: t.color('gold')),
            ),
            if (o.activity.isNotEmpty)
              Text(
                o.activity,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: small,
              ),
          ],
        ),
      ),
    ),
  );
}
