// The health lights of /api/glance (`health.{life,gear,readiness,merc,supplies}`: light ok|warn|bad|unknown, word,
// optional detail) and the defences of /api/hero (`stats.{resists,attrs,defense,damage}`; each part is absent when the
// bot does not read it). V: internal/watch/glance.go GlanceHealth, internal/watch/hero.go HeroStats. A missing key is
// shown as unknown, never as a made-up value.

enum Light { ok, warn, bad, unknown }

Light _light(Object? v) => switch (v) {
  'ok' => Light.ok,
  'warn' => Light.warn,
  'bad' => Light.bad,
  _ => Light.unknown,
};

class HealthLight {
  HealthLight(this.label, Map<String, dynamic>? j)
    : light = _light(j?['light']),
      word = (j?['word'] as String?) ?? 'unknown',
      detail = (j?['detail'] as String?) ?? '';
  final String label, word, detail;
  final Light light;
}

class HealthModel {
  HealthModel._(
    this.lights,
    this.resists,
    this.defense,
    this.damage,
    this.readyReason,
    this.lifeLostPerMin,
  );

  /// [glance] and [hero] are the raw replies; either may be null (not loaded yet).
  factory HealthModel.from(
    Map<String, dynamic>? glance,
    Map<String, dynamic>? hero,
  ) {
    Map<String, dynamic>? m(Object? v) =>
        v is Map ? v.cast<String, dynamic>() : null;
    final h = m(glance?['health']);
    final stats = m(hero?['stats']);
    final r = m(stats?['resists']);
    final d = m(stats?['damage']);
    final rd = m(stats?['readiness']);
    final intake = m(glance?['intake']);
    return HealthModel._(
      [
        for (final k in const ['life', 'gear', 'readiness', 'merc', 'supplies'])
          HealthLight(k[0].toUpperCase() + k.substring(1), m(h?[k])),
      ],
      r == null
          ? const {}
          : {
              for (final k in const ['fire', 'cold', 'light', 'poison'])
                if (r[k] is num) k: (r[k] as num).toInt(),
            },
      (stats?['defense'] as num?)?.toInt(),
      d?['min'] is num && d?['max'] is num
          ? ((d!['min'] as num).toInt(), (d['max'] as num).toInt())
          : null,
      [
        if (rd?['area'] is String && rd!['area'] != '') rd['area'],
        if (rd?['reason'] is String && rd!['reason'] != '') rd['reason'],
      ].join(': '),
      (intake?['lifeLostPerMin'] as num?)?.toDouble(),
    );
  }

  final List<HealthLight> lights;

  /// fire, cold, light, poison in percent; empty while the bot does not report them.
  final Map<String, int> resists;
  final int? defense;
  final (int, int)? damage;

  /// `stats.readiness` area and first reason ("Cave: no fire resistance"); '' when the bot reports none (V: HeroReadiness).
  final String readyReason;

  /// `glance.intake.lifeLostPerMin`, life lost per minute over the last few minutes; null when absent (V: GlanceIntake).
  final double? lifeLostPerMin;

  /// Lights worth a sentence under the strip: anything not ok, with the bot's own detail.
  List<HealthLight> get notes => [
    for (final l in lights)
      if (l.light != Light.ok &&
          l.light != Light.unknown &&
          l.detail.isNotEmpty)
        l,
  ];

  /// False when the reply carried no health block at all: the strip is then left out.
  bool get hasLights => lights.any((l) => l.light != Light.unknown);
}
