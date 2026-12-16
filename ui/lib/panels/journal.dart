// Journal section (read-only): the bot's thoughts and answers, newest first, with kind, text and run time.
// Data: GET /api/journal through [JournalModel]. No buttons, no emoji.
import 'package:flutter/widgets.dart';

import '../state/journal_model.dart';
import '../layout/window_class.dart';
import '../theme/tokens.dart';
import 'alerts.dart' show clock;

String kindWord(String k) => switch (k) {
  '' => 'Note',
  'notsure' => 'Not sure',
  'confirm-yes' => 'Confirmed',
  'confirm-no' => 'Declined',
  'revoked' => 'Taken back',
  'revoked-all' => 'All taken back',
  'rebirth' => 'Rebirth',
  _ => k[0].toUpperCase() + k.substring(1),
};

class JournalPanel extends StatelessWidget {
  const JournalPanel({super.key, required this.model});
  final JournalModel model;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return ListenableBuilder(
      listenable: model,
      builder: (c, _) {
        final v = model.view;
        if (v == null) {
          return _Note(
            model.state == JournalState.error
                ? 'Journal unavailable'
                : 'Loading journal...',
          );
        }
        final rows = v.lines.reversed.toList();
        return SingleChildScrollView(
          child: _Capped(
            child: (_) => Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Journal',
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('title'),
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (v.total > rows.length)
                  _Note('Showing the latest ${rows.length} of ${v.total}.'),
                if (rows.isEmpty)
                  const _Note('Nothing yet. The bot writes its thoughts here.')
                else
                  Padding(
                    padding: EdgeInsets.only(top: t.space('x4')),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [for (final r in rows) _Row(r: r)],
                    ),
                  ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _Note extends StatelessWidget {
  const _Note(this.text);
  final String text;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x2')),
      child: Text(
        text,
        style: TextStyle(color: t.color('textDim'), fontSize: t.type('body')),
      ),
    );
  }
}

class _Row extends StatelessWidget {
  const _Row({required this.r});
  final JournalLine r;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Semantics(
      container: true,
      label: '${kindWord(r.kind)}: ${r.text}',
      child: Container(
        margin: EdgeInsets.only(bottom: t.space('x2')),
        padding: EdgeInsets.all(t.space('x3')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('md')),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    kindWord(r.kind),
                    style: TextStyle(
                      color: t.color('textDim'),
                      fontSize: t.type('small'),
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                Text(
                  clock(r.t),
                  style: TextStyle(
                    color: t.color('textMute'),
                    fontSize: t.type('small'),
                  ),
                ),
              ],
            ),
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Text(
                r.text,
                style: TextStyle(
                  color: t.color('text'),
                  fontSize: t.type('body'),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Centred and capped by the window class (card uirespsections), like builds.dart. A bare host with unbounded width
/// keeps the old 760 px column.
class _Capped extends StatelessWidget {
  const _Capped({required this.child});
  final Widget Function(double maxWidth) child;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (c, box) {
      if (!box.maxWidth.isFinite) return child(760);
      final cap =
          contentCap(WindowClassScope.of(c), ContentKind.list) ??
          double.infinity;
      final width = box.maxWidth < cap ? box.maxWidth : cap;
      return Align(
        alignment: Alignment.topCenter,
        child: SizedBox(width: width, child: child(width)),
      );
    },
  );
}
