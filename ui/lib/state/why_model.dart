// The status line and the inspectable "why". Sources (V: internal/watch/whyline.go WhylineView, internal/bot/explain.go
// ExplainView, read 2026-12-13):
//   GET /api/whyline  {schema, code, text, since, history:[{t, code, text}]}   the held sentence and the last reasons
//   GET /api/explain  {enabled, explain:{decisions[], refusals[], journey, difficulty, notices[], ...}} or {enabled:false}
// Explain is optional: a bot without a source (enabled false) or an older one without the route still shows the line.
// Only the fields below are read; every one may be absent and is then left out, never invented.
import '../data/client.dart';
import '../data/session.dart';
import 'scoped_loader.dart';

class WhyEntry {
  WhyEntry(Map<String, dynamic> j)
    : t = (j['t'] as num?)?.toDouble() ?? 0,
      code = j['code'] as String? ?? '',
      text = j['text'] as String? ?? '';
  final double t;
  final String code, text;
}

class Refusal {
  Refusal(Map<String, dynamic> j)
    : what = j['what'] as String? ?? '',
      need = j['need'] as String? ?? '',
      wake = j['wake'] as String? ?? '',
      count = (j['count'] as num?)?.toInt() ?? 1;
  final String what, need, wake;
  final int count;
}

class Decision {
  Decision(Map<String, dynamic> j)
    : code = j['code'] as String? ?? '',
      area = j['area'] as String? ?? '',
      family = j['family'] as String? ?? '';
  final String code, area, family;
}

class WhyView {
  WhyView(
    Map<String, dynamic>? line,
    Map<String, dynamic>? explain, [
    Map<String, dynamic>? glance,
  ]) : serverVerdict = glance?['verdict'] as String? ?? '',
       verdictReason = glance?['verdictReason'] as String? ?? '',
       text = line?['text'] as String? ?? '',
       history = [
         for (final h in (line?['history'] as List?) ?? const [])
           if (h is Map<String, dynamic>) WhyEntry(h),
       ],
       refusals = [
         for (final r in (explain?['refusals'] as List?) ?? const [])
           if (r is Map<String, dynamic>) Refusal(r),
       ],
       decisions = [
         for (final d in (explain?['decisions'] as List?) ?? const [])
           if (d is Map<String, dynamic>) Decision(d),
       ],
       journey = explain?['journey'] as String? ?? '',
       difficulty = explain?['difficulty'] as String? ?? '',
       notices = [
         for (final n in (explain?['notices'] as List?) ?? const [])
           if (n is String) n,
       ],
       hasExplain = explain != null;
  final String text, journey, difficulty;

  /// Contract 1.6 glance `verdict` and `verdictReason`; empty from a 1.5 server.
  final String serverVerdict, verdictReason;
  final List<WhyEntry> history;
  final List<Refusal> refusals;

  /// Oldest first, as the bot keeps them.
  final List<Decision> decisions;
  final List<String> notices;
  final bool hasExplain;

  bool get isEmpty => text.isEmpty;
}

Future<WhyView> loadWhy(ApiClient api) async {
  final line = await api.getJson('/api/whyline');
  Map<String, dynamic>? ex;
  try {
    final r = await api.getJson('/api/explain');
    if (r['enabled'] == true && r['explain'] is Map) {
      ex = (r['explain'] as Map).cast<String, dynamic>();
    }
  } catch (_) {}
  Map<String, dynamic>? gl;
  try {
    gl = await api.getJson('/api/glance');
  } catch (_) {}
  return WhyView(line, ex, gl);
}

/// The whyline is held 3 s by the server; re-read on hero and glance changes at most that often.
ScopedLoader<WhyView> whyModel(ApiClient api, Session? session) => ScopedLoader(
  () => loadWhy(api),
  session: session,
  topics: const {'hero', 'glance', 'return'},
  minGap: const Duration(seconds: 3),
);
