// Where the client gets the access token and how it is kept.
// Rules (card uiclient): the token comes from the environment, never from argv, is never written to disk, never goes
// into a URL, and prints as "***" so a stray log line cannot leak it.
import 'dart:io';

import 'addr_file.dart';

const envToken = 'DIDLE_UI_TOKEN';

/// A file holding the token (one line), for an app started from Finder where no environment is set. Read, never
/// written by the UI. Default: `~/Library/Application Support/d.idle/ui-token` (U: no bot command writes it yet).
const envTokenFile = 'DIDLE_UI_TOKEN_FILE';
const envAddr = 'DIDLE_UI_ADDR';

/// The first-slice names, still honoured as a fallback.
const legacyEnvAddr = 'D2_API';
const legacyEnvToken = 'D2_TOKEN';

/// The watch API of `d2bot --watch` (read-only viewer listener, default 127.0.0.1:8891). 8890 is the d2watch dashboard.
const defaultAddr = 'http://127.0.0.1:8891';

/// Optional base URL of the separate answer listener (default 127.0.0.1:8892 in d2bot). Empty: ask GET /api/config
/// for `answerBase` / `answerPort`, else post to the API address.
const envAnswerAddr = 'DIDLE_UI_ANSWER_ADDR';

String answerAddrFromEnv([Map<String, String>? env]) =>
    (env ?? Platform.environment)[envAnswerAddr] ?? '';

/// Where the token file is looked for: [envTokenFile], else the d.idle data dir under HOME. Null when neither is known.
String? tokenFilePath(Map<String, String> env) {
  final f = env[envTokenFile] ?? '';
  if (f.isNotEmpty) return f;
  final h = env['HOME'] ?? '';
  return h.isEmpty ? null : '$h/Library/Application Support/d.idle/ui-token';
}

/// The token from [envToken], else (legacy name, then) the first line of the token file; empty when none. A missing
/// or unreadable file is "no token", never an error.
String _tokenFrom(Map<String, String> env, {bool legacy = false}) {
  var t = env[envToken] ?? '';
  if (t.isEmpty && legacy) t = env[legacyEnvToken] ?? '';
  if (t.isNotEmpty) return t;
  final p = tokenFilePath(env);
  if (p == null) return '';
  try {
    final lines = File(p).readAsLinesSync();
    return lines.isEmpty ? '' : lines.first.trim();
  } on FileSystemException {
    return '';
  }
}

/// True when [addr] points at this machine (the bot's watch listener needs no token there unless one is configured).
bool isLoopbackAddr(String addr) {
  final h = Uri.tryParse(addr)?.host ?? '';
  return h == '127.0.0.1' || h == 'localhost' || h == '::1';
}

/// A token that redacts itself. Use [reveal] only where the header is set.
class Secret {
  const Secret(this._v);
  final String _v;
  bool get isEmpty => _v.isEmpty;
  String reveal() => _v;
  @override
  String toString() => _v.isEmpty ? '(none)' : '***';
  @override
  bool operator ==(Object other) => other is Secret && other._v == _v;
  @override
  int get hashCode => _v.hashCode;
}

/// Returns the current token. Called again after a 401, so a provider that reads a changing source (a keychain item,
/// a file the user rotated) picks up the new value; a fixed one just returns the same.
typedef TokenSource = Secret Function();

Secret Function() fixedToken(String t) =>
    () => Secret(t);

/// The address in use now; empty means "use the configured one".
typedef AddrSource = String Function();

class ClientEnv {
  const ClientEnv(this.addr, this.token, {this.addrSource});

  /// True when the address is not one the owner set: see [ApiClient.verifyBase].
  bool get verifyBase => addrSource != null;

  /// The configured address (env, else the default); [addrSource], when set, may override it per request.
  final String addr;
  final TokenSource token;

  /// Set only when no address was configured in the environment: the `ui-addr` file, re-read on each call.
  final AddrSource? addrSource;

  /// Reads DIDLE_UI_ADDR and DIDLE_UI_TOKEN. [env] defaults to the process environment (tests pass a map). The token
  /// is re-read from [env] on every call of the source, so a changed value is seen after a 401.
  factory ClientEnv.fromEnv([Map<String, String>? env]) {
    final e = env ?? Platform.environment;
    final a = e[envAddr] ?? '';
    return ClientEnv(
      a.isEmpty ? defaultAddr : a,
      () => Secret(_tokenFrom(e)),
      addrSource: a.isEmpty ? () => readAddrFile(addrFilePath(e)) : null,
    );
  }

  /// [ClientEnv.fromEnv] plus the old first-slice names: D2_API and D2_TOKEN are used only where the DIDLE_UI_ name is
  /// absent, and [note] gets one line saying so (the line never contains a value).
  factory ClientEnv.withLegacy(
    Map<String, String>? env, {
    void Function(String)? note,
  }) {
    String get(String k) => (env ?? Platform.environment)[k] ?? '';
    final legacyAddr = get(envAddr).isEmpty && get(legacyEnvAddr).isNotEmpty;
    final legacyTok = get(envToken).isEmpty && get(legacyEnvToken).isNotEmpty;
    if (legacyAddr || legacyTok) {
      note?.call(
        'deprecated: $legacyEnvAddr and $legacyEnvToken are read only as a fallback; set $envAddr and $envToken',
      );
    }
    final e = env ?? Platform.environment;
    final configured = get(envAddr).isNotEmpty
        ? get(envAddr)
        : get(legacyEnvAddr);
    return ClientEnv(
      configured.isNotEmpty ? configured : defaultAddr,
      () => Secret(_tokenFrom(e, legacy: true)),
      addrSource: configured.isEmpty
          ? () => readAddrFile(addrFilePath(e))
          : null,
    );
  }
}
