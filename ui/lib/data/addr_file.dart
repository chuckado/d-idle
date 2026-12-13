// The address file: a launch without the launcher (Finder, a dock icon) has no environment and the bot's port is random per
// run, so the bot writes its watch address into `ui-addr` next to `ui-token` and the app reads it again on every request.
// First line only: `http://127.0.0.1:41234` or just `127.0.0.1:41234`. Read, never written by the UI. A missing, empty or
// malformed file means "no address", never an error. (U: the bot does not write this file yet; see docs/ui-rc.md request.)
import 'dart:io';

const envAddrFile = 'DIDLE_UI_ADDR_FILE';

/// Where the address file is looked for: [envAddrFile], else `ui-addr` beside the token file ([envTokenFile] when set, else the
/// d.idle data dir under HOME). Null when none of them is known.
String? addrFilePath(Map<String, String> env) {
  final f = env[envAddrFile] ?? '';
  if (f.isNotEmpty) return f;
  final tf = env['DIDLE_UI_TOKEN_FILE'] ?? '';
  if (tf.isNotEmpty) {
    final i = tf.lastIndexOf('/');
    return i < 0 ? 'ui-addr' : '${tf.substring(0, i)}/ui-addr';
  }
  final h = env['HOME'] ?? '';
  return h.isEmpty ? null : '$h/Library/Application Support/d.idle/ui-addr';
}

/// The address in the first line of [path], as a base URL without a trailing slash; empty when absent or not an address.
String readAddrFile(String? path) {
  if (path == null) return '';
  String line;
  try {
    final lines = File(path).readAsLinesSync();
    if (lines.isEmpty) return '';
    line = lines.first.trim();
  } on FileSystemException {
    return '';
  }
  if (line.isEmpty || line.contains(RegExp(r'\s'))) return '';
  if (!line.contains('://')) line = 'http://$line';
  final u = Uri.tryParse(line);
  if (u == null || !u.hasAuthority || u.host.isEmpty) return '';
  if (u.scheme != 'http' && u.scheme != 'https') return '';
  return line.replaceAll(RegExp(r'/+$'), '');
}
