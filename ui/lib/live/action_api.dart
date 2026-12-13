// The one seam every button of the app posts through: a route and an optional body to the answer listener, back a reply
// that carries the bot's own words. Implemented by HttpLiveApi (live_api.dart); tests pass a fake. Never invents a route.
class ActionReply {
  const ActionReply(
    this.status, {
    this.ok = false,
    this.pending = false,
    this.already = false,
    this.code = '',
    this.reason = '',
    this.body = const {},
    this.charterPrice = 0,
    this.charterText = '',
  });

  /// Reads the reply JSON of the quest, pause and update routes (`ok`, `pending`, `already`, `code`, `reason` or `error`).
  factory ActionReply.parse(int status, Object? j) {
    final m = j is Map ? j : const {};
    return ActionReply(
      status,
      ok: status >= 200 && status < 300 && (m['ok'] as bool? ?? true),
      pending: m['pending'] as bool? ?? false,
      already: m['already'] as bool? ?? false,
      code: m['code'] as String? ?? '',
      reason: (m['reason'] ?? m['error']) as String? ?? '',
      body: m.cast<String, dynamic>(),
      charterPrice:
          ((m['charter'] is Map ? (m['charter'] as Map)['price'] : null)
                  as num?)
              ?.toInt() ??
          0,
      charterText:
          (m['charter'] is Map ? (m['charter'] as Map)['text'] : null)
              as String? ??
          '',
    );
  }

  final int status;
  final bool ok, pending, already;
  final String code, reason;

  /// The whole reply object, for routes that answer more than the common fields (the vault's sale, quote and failures).
  final Map<String, dynamic> body;

  /// An order above the zone range answers 402 `charter-needed` with the price and the hero's warning (V http_answer.go);
  /// sending it again with `approve` pays it.
  final int charterPrice;
  final String charterText;
  bool get charterNeeded => code == 'charter-needed';

  static String _plainRefusal(int status) => switch (status) {
    404 || 405 => 'this bot does not know that yet',
    >= 500 => 'the bot ran into a problem',
    _ => 'the bot said no',
  };

  /// One line for the player: the bot's words when it gave some, else a plain fallback.
  String line(String label) {
    if (status == 401 || status == 403) {
      return '$label: the access token is missing or wrong';
    }
    if (!ok) {
      return '$label: ${reason.isEmpty ? _plainRefusal(status) : reason}';
    }
    if (already) return '$label: already done';
    if (reason.isNotEmpty) return '$label: $reason';
    return pending ? '$label: sent, the bot is on it' : '$label: done';
  }
}

abstract class ActionApi {
  bool get hasToken;

  /// POSTs [body] (JSON, omitted when null) to [path] on the answer listener. A refusal is a reply with `ok` false;
  /// only a network failure throws.
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]);
}
