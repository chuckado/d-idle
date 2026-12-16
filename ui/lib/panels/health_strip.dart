// A row of five health lights (life, gear, readiness, merc, supplies) and, when the bot reports them, the four
// resistances with defense and damage. Read-only; colours from tokens (good, warn, bad, textMute). The light is also
// spelled in words (semantics and the word under it), so colour is never the only signal.
import 'package:flutter/widgets.dart';

import '../state/health_model.dart';
import '../theme/tokens.dart';

class HealthStrip extends StatelessWidget {
  const HealthStrip({super.key, required this.health});
  final HealthModel health;

  static String _spoken(Light l) => switch (l) {
    Light.ok => 'good',
    Light.warn => 'caution',
    Light.bad => 'bad',
    Light.unknown => 'unknown',
  };

  @override
  Widget build(BuildContext context) {
    if (!health.hasLights && health.resists.isEmpty && health.notes.isEmpty) {
      return const SizedBox.shrink();
    }
    final t = TokenScope.of(context);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    Color col(Light l) => switch (l) {
      Light.ok => t.color('good'),
      Light.warn => t.color('warn'),
      Light.bad => t.color('bad'),
      Light.unknown => t.color('textMute'),
    };
    final r = health.resists;
    final extra = [
      if (health.defense != null) 'Defense ${health.defense}',
      if (health.damage != null)
        'Damage ${health.damage!.$1}-${health.damage!.$2}',
    ].join('   ');
    // The game's own labels and order (Fire, Cold, Lightning, Poison).
    const names = {
      'fire': 'Fire',
      'cold': 'Cold',
      'light': 'Lightning',
      'poison': 'Poison',
    };
    final resLine = [
      for (final e in r.entries) '${names[e.key] ?? e.key} ${e.value}',
    ].join('  ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            for (final l in health.lights)
              Expanded(
                child: Semantics(
                  container: true,
                  label:
                      '${l.label}: ${_spoken(l.light)}, ${l.word}.${l.detail.isEmpty ? '' : ' ${l.detail}'}',
                  child: ExcludeSemantics(
                    child: Column(
                      children: [
                        Container(
                          key: ValueKey('light-${l.label.toLowerCase()}'),
                          width: 12,
                          height: 12,
                          decoration: BoxDecoration(
                            shape: BoxShape.circle,
                            color: col(l.light),
                          ),
                        ),
                        SizedBox(height: t.space('x1')),
                        Text(l.label, style: dim),
                        Text(
                          l.word,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            color: col(l.light),
                            fontSize: t.type('small'),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
          ],
        ),
        // The mercenary has its own line with the buttons; the light above is enough here.
        for (final l in health.notes.where(
          (n) => n.label.toLowerCase() != 'merc',
        ))
          Padding(
            key: ValueKey('note-${l.label.toLowerCase()}'),
            padding: EdgeInsets.only(top: t.space('x1')),
            child: Semantics(
              container: true,
              label: '${l.label}: ${l.detail}',
              child: ExcludeSemantics(
                child: Text(
                  '${l.label}: ${l.detail}',
                  style: TextStyle(
                    color: col(l.light),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
            ),
          ),
        // The readiness note above already carries the area and the reason; a second line would say it twice.
        if (health.readyReason.isNotEmpty &&
            !health.notes.any((n) => n.label.toLowerCase() == 'readiness'))
          Padding(
            key: const ValueKey('ready-reason'),
            padding: EdgeInsets.only(top: t.space('x1')),
            child: Text('Readiness: ${health.readyReason}', style: dim),
          ),
        if (health.lifeLostPerMin != null && health.lifeLostPerMin! > 0)
          Padding(
            key: const ValueKey('intake'),
            padding: EdgeInsets.only(top: t.space('x1')),
            child: Text(
              'Life loss ${health.lifeLostPerMin!.round()}/min',
              style: dim,
            ),
          ),
        if (resLine.isNotEmpty)
          Padding(
            key: const ValueKey('resists'),
            padding: EdgeInsets.only(top: t.space('x2')),
            child: Semantics(
              container: true,
              label:
                  'Resistances ${r.entries.map((e) => '${names[e.key] ?? e.key} ${e.value} percent').join(', ')}',
              child: ExcludeSemantics(
                child: Text('Resist $resLine', style: dim),
              ),
            ),
          ),
        if (extra.isNotEmpty)
          Padding(
            key: const ValueKey('defense-damage'),
            padding: EdgeInsets.only(top: t.space('x1')),
            child: Text(extra, style: dim),
          ),
      ],
    );
  }
}
