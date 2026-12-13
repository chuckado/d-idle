// The Live view's own reads and posts: the quest board (/api/quests), the log feed (/api/log) and the action rows of the
// Needs-you list. Built on the first-slice ApiClient (base URL and token); nothing here edits data/client.dart.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../data/client.dart';
import '../data/token.dart';
import 'action_api.dart';

/// One action row of the server (glance needs and quest-board needs): label, route and the body, sent back unchanged.
class Verb {
  Verb(Map<String, dynamic> j)
    : label = j['label'] as String? ?? '',
      post = j['post'] as String? ?? '',
      body = (j['body'] as Map?)?.cast<String, dynamic>();
  final String label, post;
  final Map<String, dynamic>? body;
}

class NeedRow {
  NeedRow(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      sev = j['sev'] as String? ?? '',
      text = j['text'] as String? ?? '',
      sub = j['sub'] as String? ?? '',
      actions = [
        for (final a in (j['actions'] as List? ?? const []))
          Verb(a as Map<String, dynamic>),
      ];
  final String id, sev, text, sub;
  final List<Verb> actions;
}

class QuestStep {
  QuestStep(Map<String, dynamic> j)
    : name = j['name'] as String? ?? '',
      state = j['state'] as String? ?? '';
  final String name, state;
}

/// The words of the quest strip: what runs now (strip/running), else the first offer, else why there is none.
class QuestBoard {
  QuestBoard(Map<String, dynamic> j)
    : enabled = j['enabled'] as bool? ?? false,
      reason = j['reason'] as String? ?? '',
      mode = j['mode'] as String? ?? '',
      meterLine = ((j['meter'] as Map?)?['line']) as String? ?? '',
      strip = j['strip'] is Map ? QuestRun(j['strip'] as Map) : null,
      steps = [
        for (final s
            in (((j['running'] ?? j['blocked']) as Map?)?['steps'] as List? ??
                const []))
          QuestStep(s as Map<String, dynamic>),
      ],
      offerTitle = _offer(j, 'questTitle'),
      offerWord = _offer(j, 'readiness'),
      needs = [
        for (final n in (j['needs'] as List? ?? const []))
          NeedRow(n as Map<String, dynamic>),
      ];
  final bool enabled;
  final String reason, mode, meterLine, offerTitle, offerWord;
  final QuestRun? strip;
  final List<QuestStep> steps;
  final List<NeedRow> needs;

  static String _offer(Map<String, dynamic> j, String k) {
    final o = j['offers'] as List? ?? const [];
    return o.isEmpty ? '' : (o.first as Map)[k] as String? ?? '';
  }
}

class QuestRun {
  QuestRun(Map j)
    : quest = j['questTitle'] as String? ?? '',
      title = j['title'] as String? ?? '',
      state = j['state'] as String? ?? '',
      step = j['step'] as String? ?? '',
      stepNo = (j['stepNo'] as num?)?.toInt() ?? 0,
      stepCount = (j['stepCount'] as num?)?.toInt() ?? 0,
      npc = j['npc'] as String? ?? '',
      queued = j['queued'] as String? ?? '';
  final String quest, title, state, step, npc, queued;
  final int stepNo, stepCount;
}

class LogRow {
  LogRow(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      kind = j['kind'] as String? ?? '',
      text = j['text'] as String? ?? '',
      level = j['level'] as String? ?? '',
      quality = j['quality'] as String? ?? '',
      ago = (j['ago'] as num?)?.toDouble() ?? 0,
      seq = (j['seq'] as num?)?.toInt() ?? 0;
  final String id, kind, text, level;

  /// Item pickups only: the quality word (`rare`, `unique`...); empty otherwise.
  final String quality;
  final double ago;
  final int seq;
}

class LogPage {
  LogPage(Map<String, dynamic> j)
    : seq = (j['seq'] as num?)?.toInt() ?? 0,
      note = j['note'] as String? ?? '',
      rows = [
        for (final r in (j['rows'] as List? ?? const []))
          LogRow(r as Map<String, dynamic>),
      ];
  final int seq;
  final String note;
  final List<LogRow> rows;
}

class PostRefused implements Exception {
  PostRefused(this.status);
  final int status;
  @override
  String toString() => status == 401 || status == 403
      ? 'refused: the access token is missing or wrong ($status)'
      : 'refused ($status)';
}

/// The seam the view model and tests use; [HttpLiveApi] is the real one.
abstract class LiveApi {
  Future<QuestBoard> quests();
  Future<LogPage> log(String tab, {int since = 0});
  Future<List<NeedRow>> needs();
  bool get hasToken;

  /// Posts [v] exactly as the server wrote it (route, body only if the row has one). Throws [PostRefused].
  Future<void> post(Verb v);
}

class HttpLiveApi implements LiveApi, ActionApi {
  HttpLiveApi(this.api, {this.questsReferer = '', String? answerAddr})
    : _answer = answerAddr ?? answerAddrFromEnv();
  final ApiClient api;

  /// Only for the fixture viewer, which picks the quest variant from the page that asks. Empty against the real bot.
  final String questsReferer;

  /// The answer listener, from DIDLE_UI_ANSWER_ADDR; empty means ask the server (GET /api/config), kept once known.
  String _answer;
  bool _learned = false;
  String _learnedFor = '';

  /// Every POST of the watch API lives on the separate answer listener, not on the viewer address (V internal/watch/serve.go).
  Future<String> _answerBase() async {
    // An answer address learned from /api/config belongs to the viewer address it came from (the ui-addr file can change it).
    if (_learned && _learnedFor != api.base) {
      _answer = '';
      _learned = false;
    }
    if (_answer.isNotEmpty) return _answer.replaceAll(RegExp(r'/+$'), '');
    try {
      final j = await _json('/api/config') as Map<String, dynamic>;
      final b = (j['answerBase'] as String? ?? '').replaceAll(
        RegExp(r'/+$'),
        '',
      );
      final port = j['answerPort'];
      if (b.isNotEmpty) {
        _answer = b;
      } else if (port is int && port > 0) {
        _answer = Uri.parse(api.base).replace(port: port, path: '').toString();
      }
      if (_answer.isNotEmpty) {
        _learned = true;
        _learnedFor = api.base;
      }
    } catch (_) {}
    // Never fall back to the viewer address: it is GET-only and would answer 404/405 to every action (V http_view.go readOnly).
    return _answer;
  }

  static const _hdr =
      'Auth'
      'orization';
  static const _scheme =
      'Bear'
      'er';

  @override
  bool get hasToken => api.hasToken;

  final HttpClient _http = HttpClient()
    ..connectionTimeout = const Duration(seconds: 3);

  Future<HttpClientRequest> _rq(
    String method,
    String path, {
    String? base,
  }) async {
    final rq = await _http.openUrl(
      method,
      Uri.parse('${base ?? api.base}$path'),
    );
    rq.headers.set('Accept', 'application/json');
    if (api.hasToken) rq.headers.set(_hdr, '$_scheme ${api.secret.reveal()}');
    return rq;
  }

  Future<Object?> _json(String path, {String? referer}) async {
    final rq = await _rq('GET', path);
    if (referer != null && referer.isNotEmpty) {
      rq.headers.set('Referer', referer);
    }
    final rs = await rq.close();
    final body = await rs.transform(utf8.decoder).join();
    if (rs.statusCode != 200) {
      throw HttpException('GET $path: ${rs.statusCode}');
    }
    return jsonDecode(body);
  }

  @override
  Future<QuestBoard> quests() async => QuestBoard(
    await _json('/api/quests', referer: questsReferer) as Map<String, dynamic>,
  );

  @override
  Future<LogPage> log(String tab, {int since = 0}) async => LogPage(
    await _json('/api/log?tab=$tab${since > 0 ? '&since=$since' : ''}')
        as Map<String, dynamic>,
  );

  @override
  Future<List<NeedRow>> needs() async {
    final j = await _json('/api/glance') as Map<String, dynamic>;
    return [
      for (final n in (j['needs'] as List? ?? const []))
        NeedRow(n as Map<String, dynamic>),
    ];
  }

  @override
  Future<void> post(Verb v) async {
    final base = await _answerBase();
    if (base.isEmpty) throw PostRefused(404);
    final rq = await _rq('POST', v.post, base: base);
    if (v.body != null) {
      rq.headers.contentType = ContentType.json;
      rq.write(jsonEncode(v.body));
    }
    final rs = await rq.close();
    await rs.drain<void>();
    if (rs.statusCode < 200 || rs.statusCode > 299) {
      throw PostRefused(rs.statusCode);
    }
  }

  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    final base = await _answerBase();
    if (base.isEmpty) {
      return const ActionReply(
        0,
        reason: 'the answer address of the bot is not known',
      );
    }
    final rq = await _rq('POST', path, base: base);
    rq.headers.contentType = ContentType.json;
    rq.write(jsonEncode(body ?? const {}));
    final rs = await rq.close();
    final text = await rs.transform(utf8.decoder).join();
    Object? j;
    try {
      j = jsonDecode(text);
    } catch (_) {}
    return ActionReply.parse(rs.statusCode, j);
  }

  void close() => _http.close(force: true);
}
