// Alerts section (read-only): what the bot raised, newest first, with kind, severity and the time it happened.
// Data: GET /api/alerts through [AlertsModel]; new alerts arrive on the SSE topic `alerts`. No buttons, no sound, no emoji.
import 'package:flutter/widgets.dart';

import '../state/alerts_model.dart';
import '../theme/tokens.dart';

String clock(double t) {
  final s = t.floor();
  final h = s ~/ 3600, m = (s % 3600) ~/ 60, sec = s % 60;
  String p(int n) => n.toString().padLeft(2, '0');
  return h > 0 ? '$h:${p(m)}:${p(sec)}' : '${p(m)}:${p(sec)}';
}

String severityWord(String s) => switch (s) {
  'alarm' => 'Alarm',
  'warn' => 'Warning',
  'info' => 'Info',
  '' => 'Notice',
  _ => s[0].toUpperCase() + s.substring(1),
};

class AlertsPanel extends StatelessWidget {
  const AlertsPanel({super.key, required this.model});
  final AlertsModel model;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return ListenableBuilder(
      listenable: model,
      builder: (c, _) {
        final v = model.view;
        if (v == null) {
          return _Note(
            model.state == AlertsState.error
                ? 'Alerts unavailable'
                : 'Loading alerts...',
          );
        }
        final rows = v.rows.reversed.toList();
        return SingleChildScrollView(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 760),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  v.title.isEmpty ? 'Alerts' : v.title,
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('title'),
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (!v.open && v.teaser.isNotEmpty) _Note(v.teaser),
                if (v.consent.isNotEmpty) _Note(v.consent),
                if (rows.isEmpty)
                  const _Note(
                    'No alerts. The bot will list anything it raises here.',
                  )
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
  final AlertRow r;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final tone = switch (r.severity) {
      'alarm' => 'bad',
      'warn' => 'warn',
      'good' => 'good',
      _ => 'textDim',
    };
    final kind = r.kind.isEmpty ? '' : '${r.kind}  -  ';
    return Semantics(
      container: true,
      label: '${severityWord(r.severity)}: ${r.text}',
      child: Container(
        margin: EdgeInsets.only(bottom: t.space('x2')),
        padding: EdgeInsets.all(t.space('x3')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('md')),
          border: Border.all(color: t.color(tone)),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    '$kind${severityWord(r.severity)}',
                    style: TextStyle(
                      color: t.color(tone),
                      fontSize: t.type('small'),
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                Text(
                  '#${r.seq}  ${clock(r.t)}',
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
