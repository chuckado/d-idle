// What the first-run and connection-failed screens say. Pure functions, no widgets: the shell (panels/shell.dart,
// app.dart) calls [adviceFor] with the Session's error kind and shows [ConnectionAdvice.title] and `.steps`.
// Texts never contain the token.
import 'dart:io';

import 'errors.dart';
import 'token.dart';

class ConnectionAdvice {
  const ConnectionAdvice(this.title, this.steps);
  final String title;
  final List<String> steps;
}

/// [kind] is null when the failure kind is unknown (the Session only says "offline" today). [tokenSet] is whether the
/// token source returned a value; [addr] the base URL in use.
ConnectionAdvice adviceFor(
  ApiErrorKind? kind, {
  required String addr,
  required bool tokenSet,
}) {
  switch (kind) {
    case ApiErrorKind.unauthorized:
      return ConnectionAdvice('The bot refused the access token', [
        tokenSet
            ? 'The token does not match the bot. Copy the current one from the bot ("d2bot --watch" prints the viewer link once).'
            : 'No token is set. Put it in $envToken, or on one line in the file $envTokenFile points at '
                  '(default ~/Library/Application Support/d.idle/ui-token).',
        'Then choose Retry. The token is read again on every attempt.',
      ]);
    case ApiErrorKind.schemaTooNew:
      return const ConnectionAdvice('This app is older than the bot', [
        'Update d.idle, then restart the window.',
      ]);
    case ApiErrorKind.server || ApiErrorKind.badBody:
      return ConnectionAdvice('The bot answered with an error', [
        'Check that $addr is the watch API of "d2bot --watch" (default $defaultAddr), not the d2watch dashboard (port 8890).',
      ]);
    case ApiErrorKind.offline ||
        ApiErrorKind.notFound ||
        ApiErrorKind.rejected ||
        null:
      return ConnectionAdvice('Cannot reach the bot at $addr', [
        'Start the bot with "d2bot --watch" (it listens on $defaultAddr by default).',
        if (!isLoopbackAddr(addr) && !tokenSet)
          'The address is not this machine, so the bot needs a token: set $envToken.',
        'To use another address set $envAddr. The window keeps retrying by itself.',
      ]);
  }
}

/// Version, commit and date of this build, from `Contents/Resources/BUILD` of the app bundle (written by
/// `tools/macsign.sh --stamp-ui`). Outside a bundle (flutter run, tests) the file is absent: the fields are empty.
class AboutInfo {
  const AboutInfo(this.fields);
  final Map<String, String> fields;
  String get version => fields['version'] ?? '';
  String get commit => fields['commit'] ?? '';
  String get date => fields['date'] ?? '';
  String get stamp => fields['stamp'] ?? '';
  bool get known => version.isNotEmpty;

  /// One line for a window title, a log or `--version`.
  String get line => known
      ? 'd.idle window $version (${commit.length > 9 ? commit.substring(0, 9) : commit})'
      : 'd.idle window (development build)';

  factory AboutInfo.parse(String text) {
    final m = <String, String>{};
    for (final l in text.split('\n')) {
      final i = l.indexOf('=');
      if (i > 0) m[l.substring(0, i).trim()] = l.substring(i + 1).trim();
    }
    return AboutInfo(m);
  }

  /// Reads the BUILD file next to the executable (`X.app/Contents/MacOS/x` gives `X.app/Contents/Resources/BUILD`).
  static AboutInfo load({String? executable}) {
    final exe = executable ?? Platform.resolvedExecutable;
    final contents = File(exe).parent.parent.path;
    try {
      return AboutInfo.parse(
        File('$contents/Resources/BUILD').readAsStringSync(),
      );
    } on FileSystemException {
      return const AboutInfo({});
    }
  }
}
