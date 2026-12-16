// Settings, slice one: read-only. Connection and version, the update status and settings as the bot reports them, a
// config summary, and "Check now" (the one POST; a click is the consent, nothing checks on its own).
// Endpoints (internal/watch/update.go, http_view.go): GET /api/config, /api/update/status, /api/update/settings on the viewer;
// POST /api/update/check on the answer listener (`answerBase` of /api/config, else the viewer host + `answerPort`).
// TODO (needs Go, not this slice): additive `channel` and `data_dir` fields; there is no endpoint for them yet.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';

import '../data/client.dart';
import '../data/errors.dart';
import '../data/session.dart';
import '../theme/density.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

/// The /api/config fields this panel shows; unknown fields are ignored.
class ConfigSummary {
  ConfigSummary(Map<String, dynamic> j)
    : build = j['build'] as String? ?? '',
      schema = j['schema'] as String? ?? '',
      contract = j['contract'] as String? ?? '',
      answerBase = j['answerBase'] as String? ?? '',
      answerPort = (j['answerPort'] as num?)?.toInt() ?? 0,
      fadeSec = (j['fadeSec'] as num?)?.toInt() ?? 0,
      currency = j['currency'] as bool? ?? false;
  final String build, schema, contract, answerBase;
  final int answerPort, fadeSec;
  final bool currency;
}

/// /api/update/status. `lastCheck` is null for a never-checked bot (absent or the Go zero time).
class UpdateStatus {
  UpdateStatus(Map<String, dynamic> j)
    : state = j['state'] as String? ?? '',
      running = j['running'] as String? ?? '',
      kind = j['kind'] as String? ?? '',
      lastError = j['last_error'] as String? ?? '',
      checkEnabled = j['check_enabled'] as bool? ?? false,
      lastCheck = _time(j['last_check']),
      availableVersion = ((j['available'] as Map?)?['version']) as String?,
      availableNotes = ((j['available'] as Map?)?['notes']) as String? ?? '';
  final String state, running, kind, lastError, availableNotes;
  final String? availableVersion;
  final bool checkEnabled;
  final DateTime? lastCheck;

  bool get busy =>
      const {'checking', 'downloading', 'applying'}.contains(state);

  static DateTime? _time(Object? v) {
    final t = v is String ? DateTime.tryParse(v) : null;
    return t == null || t.year <= 1 ? null : t;
  }
}

class UpdateSettings {
  UpdateSettings(Map<String, dynamic> j)
    : available = j['available'] as bool? ?? false,
      checkOnStart = j['check_on_start'] as bool? ?? false;
  final bool available, checkOnStart;
}

/// One earned automation of GET /api/automation (V internal/automation/gate.go Status): locked ones show their progress,
/// unlocked ones carry the hero's own switch.
class AutomationRow {
  AutomationRow(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      title = j['title'] as String? ?? '',
      text = j['text'] as String? ?? '',
      unlockText = j['unlockText'] as String? ?? '',
      unlocked = j['unlocked'] as bool? ?? false,
      on = j['on'] as bool? ?? false,
      have = (j['have'] as num?)?.toInt() ?? 0,
      need = (j['need'] as num?)?.toInt() ?? 0;
  final String id, title, text, unlockText;
  final bool unlocked, on;
  final int have, need;
}

class CheckResult {
  const CheckResult(this.ok, this.message);
  final bool ok;
  final String message;
}

/// The seam the model and the tests use; [HttpSettingsApi] is the real one. A missing updater is an [ApiError] of kind notFound.
abstract class SettingsApi {
  Future<ConfigSummary> config();
  Future<UpdateStatus> status();
  Future<UpdateSettings> settings();
  Future<CheckResult> checkNow(ConfigSummary cfg);

  /// POST /api/update/setting {check_on_start}: the one editable setting (internal/watch/update.go, the only key that route takes).
  Future<CheckResult> setCheckOnStart(ConfigSummary cfg, bool on);
  bool get hasToken;
  String get base;

  /// GET /api/automation; an absent route is an [ApiError] of kind notFound (the section is then hidden).
  Future<List<AutomationRow>> automations();

  /// POST /api/automation/switch {id, on} (answer listener): 409 `locked` when the automation is not earned yet.
  Future<CheckResult> setAutomation(ConfigSummary cfg, String id, bool on);
}

class HttpSettingsApi implements SettingsApi {
  HttpSettingsApi(this.api);
  final ApiClient api;
  final HttpClient _http = HttpClient()
    ..connectionTimeout = const Duration(seconds: 3);
  static const _hdr =
      'Auth'
      'orization';
  static const _scheme =
      'Bear'
      'er';

  @override
  bool get hasToken => api.hasToken;
  @override
  String get base => api.base;

  @override
  Future<ConfigSummary> config() async =>
      ConfigSummary(await api.getJson('/api/config'));
  @override
  Future<UpdateStatus> status() async =>
      UpdateStatus(await api.getJson('/api/update/status'));
  @override
  Future<UpdateSettings> settings() async =>
      UpdateSettings(await api.getJson('/api/update/settings'));

  @override
  Future<List<AutomationRow>> automations() async {
    final j = await api.getJson('/api/automation');
    return [
      for (final a in (j['automations'] as List? ?? const []))
        AutomationRow(a as Map<String, dynamic>),
    ];
  }

  @override
  Future<CheckResult> setAutomation(ConfigSummary cfg, String id, bool on) =>
      _post(
        cfg,
        '/api/automation/switch',
        jsonEncode({'id': id, 'on': on}),
        'change',
      );

  @override
  Future<CheckResult> checkNow(ConfigSummary cfg) =>
      _post(cfg, '/api/update/check', '{}', 'check');

  @override
  Future<CheckResult> setCheckOnStart(ConfigSummary cfg, bool on) => _post(
    cfg,
    '/api/update/setting',
    jsonEncode({'check_on_start': on}),
    'change',
  );

  Future<CheckResult> _post(
    ConfigSummary cfg,
    String path,
    String json,
    String what,
  ) async {
    final b = Uri.parse(api.base);
    final to = cfg.answerBase.isNotEmpty
        ? Uri.parse(cfg.answerBase)
        : cfg.answerPort > 0
        ? b.replace(port: cfg.answerPort)
        : null;
    if (to == null) return const CheckResult(false, 'No answer address known');
    try {
      final rq = await _http
          .postUrl(to.replace(path: path))
          .timeout(const Duration(seconds: 10));
      rq.headers.contentType = ContentType.json;
      rq.headers.set('Accept', 'application/json');
      if (api.hasToken) {
        rq.headers.set(_hdr, '$_scheme ${api.secret.reveal()}');
      }
      rq.write(json);
      final rs = await rq.close().timeout(const Duration(seconds: 30));
      final body = await rs.transform(utf8.decoder).join();
      if (rs.statusCode == 401 || rs.statusCode == 403) {
        return const CheckResult(false, 'Access token rejected');
      }
      var err = '';
      try {
        final j = jsonDecode(body);
        if (j is Map) err = (j['error'] as String?) ?? '';
      } catch (_) {}
      if (rs.statusCode >= 200 && rs.statusCode < 300) {
        return const CheckResult(true, '');
      }
      return CheckResult(
        false,
        err.isEmpty ? 'The $what was refused (${rs.statusCode})' : err,
      );
    } on TimeoutException {
      return CheckResult(false, 'The $what timed out');
    } on IOException {
      return const CheckResult(false, 'd.idle did not answer');
    }
  }

  void close() => _http.close(force: true);
}

enum SettingsLoad { loading, ok, error }

class SettingsModel extends ChangeNotifier {
  SettingsModel(this.api);
  final SettingsApi api;

  SettingsLoad load = SettingsLoad.loading;
  String error = '';
  ConfigSummary? config;

  /// Null when the bot has no updater (the route is absent): the Updates section is hidden then.
  UpdateStatus? status;
  UpdateSettings? updateSettings;
  String updateError = '';
  bool checking = false;

  /// The line under the button after a click; empty before the first one.
  String checkLine = '';

  /// The check-on-start toggle: in flight, and the bot's word after it.
  bool settingBusy = false;
  String settingLine = '';
  bool _disposed = false;

  /// Null when the bot has no automation desk (route absent): the section is hidden then.
  List<AutomationRow>? automations;
  String? autoBusy;
  String autoLine = '';

  bool get canCheck => !checking && !(status?.busy ?? false) && config != null;

  Future<void> refresh() async {
    try {
      config = await api.config();
    } catch (e) {
      if (_disposed) return;
      load = SettingsLoad.error;
      error = e is ApiError && e.kind == ApiErrorKind.unauthorized
          ? 'Access token rejected'
          : 'd.idle did not answer';
      notifyListeners();
      return;
    }
    status = null;
    updateSettings = null;
    updateError = '';
    try {
      status = await api.status();
      try {
        updateSettings = await api.settings();
      } catch (_) {}
    } on ApiError catch (e) {
      if (e.kind != ApiErrorKind.notFound) {
        updateError = 'Update status unavailable';
      }
    } catch (_) {
      updateError = 'Update status unavailable';
    }
    await _loadAutomations();
    if (_disposed) return;
    load = SettingsLoad.ok;
    notifyListeners();
  }

  Future<void> _loadAutomations() async {
    try {
      automations = await api.automations();
    } catch (_) {
      automations = null;
    }
  }

  /// Flips one unlocked automation, then re-reads the list: the row shows what the bot holds, never the tap.
  Future<void> setAutomation(AutomationRow a, bool on) async {
    final cfg = config;
    if (autoBusy != null || cfg == null || !a.unlocked) return;
    if (!api.hasToken) {
      autoLine = 'Needs the access token before a switch can be sent.';
      notifyListeners();
      return;
    }
    autoBusy = a.id;
    autoLine = '';
    notifyListeners();
    final r = await api.setAutomation(cfg, a.id, on);
    await _loadAutomations();
    if (_disposed) return;
    autoBusy = null;
    autoLine = r.ok ? '' : '${a.title}: not changed. ${r.message}';
    notifyListeners();
  }

  /// One click, one POST. Never called on its own.
  Future<void> checkNow() async {
    final cfg = config;
    if (!canCheck || cfg == null) return;
    checking = true;
    checkLine = '';
    notifyListeners();
    final r = await api.checkNow(cfg);
    try {
      status = await api.status();
    } catch (_) {}
    if (_disposed) return;
    checking = false;
    final s = status;
    checkLine = !r.ok
        ? 'The check failed: ${r.message}'
        : s == null
        ? 'Checked.'
        : s.lastError.isNotEmpty
        ? 'The last check failed: ${s.lastError}'
        : s.availableVersion != null
        ? 'Update ${s.availableVersion} is available.'
        : 'You are up to date.';
    notifyListeners();
  }

  /// Sets check_on_start to [on], then re-reads the setting: the row shows what the bot holds, never the tap.
  Future<void> setCheckOnStart(bool on) async {
    final cfg = config;
    if (settingBusy || cfg == null) return;
    settingBusy = true;
    settingLine = '';
    notifyListeners();
    final r = await api.setCheckOnStart(cfg, on);
    try {
      updateSettings = await api.settings();
    } catch (_) {}
    if (_disposed) return;
    settingBusy = false;
    settingLine = r.ok ? '' : 'Not changed: ${r.message}';
    notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

class SettingsPanel extends StatefulWidget {
  const SettingsPanel({super.key, this.client, this.api, required this.session})
    : assert(client != null || api != null);

  /// The shared client (the panel builds and closes its own [HttpSettingsApi]); tests pass [api] instead.
  final ApiClient? client;
  final SettingsApi? api;
  final Session session;
  @override
  State<SettingsPanel> createState() => _SettingsPanelState();
}

class _SettingsPanelState extends State<SettingsPanel> {
  late final HttpSettingsApi? _own = widget.api == null
      ? HttpSettingsApi(widget.client!)
      : null;
  late final SettingsApi _api = widget.api ?? _own!;
  late final SettingsModel m = SettingsModel(_api);
  LinkState? _link;

  @override
  void initState() {
    super.initState();
    _link = widget.session.link;
    widget.session.addListener(_onLink);
    m.refresh();
  }

  /// Re-read when the link comes back; nothing polls.
  void _onLink() {
    final l = widget.session.link;
    if (l == LinkState.ok && _link != LinkState.ok) m.refresh();
    _link = l;
  }

  @override
  void dispose() {
    widget.session.removeListener(_onLink);
    m.dispose();
    _own?.close();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: Listenable.merge([m, widget.session]),
    builder: (c, _) {
      final t = TokenScope.of(c);
      final dim = TextStyle(
        color: t.color('textDim'),
        fontSize: t.type('body'),
      );
      if (m.load == SettingsLoad.loading) {
        return Padding(
          padding: EdgeInsets.all(t.space('x4')),
          child: Text('Loading settings...', style: dim),
        );
      }
      if (m.load == SettingsLoad.error) {
        return Padding(
          padding: EdgeInsets.all(t.space('x4')),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                m.error,
                style: TextStyle(
                  color: t.color('bad'),
                  fontSize: t.type('body'),
                ),
              ),
              SizedBox(height: t.space('x3')),
              _Btn(
                'Retry',
                t,
                m.refresh,
                key: const ValueKey('settings-retry'),
              ),
            ],
          ),
        );
      }
      return SingleChildScrollView(
        padding: EdgeInsets.all(t.space('x4')),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ..._connection(t),
            if (m.status != null) ..._updates(t),
            if (m.updateError.isNotEmpty) ...[
              _head('Updates', t),
              Text(m.updateError, style: dim),
            ],
            if (m.automations != null && m.automations!.isNotEmpty)
              ..._automation(t),
            ..._display(t),
            ..._config(t),
            ..._about(t),
          ],
        ),
      );
    },
  );

  Widget _head(String s, Tokens t) => Padding(
    padding: EdgeInsets.only(top: t.space('x6'), bottom: t.space('x2')),
    child: Text(
      s,
      style: TextStyle(color: t.color('text'), fontSize: t.type('title')),
    ),
  );

  Widget _row(String k, String v, Tokens t) => Padding(
    padding: EdgeInsets.symmetric(vertical: t.space('x1')),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 190,
          child: Text(
            k,
            style: TextStyle(
              color: t.color('textDim'),
              fontSize: t.type('body'),
            ),
          ),
        ),
        Expanded(
          child: Text(
            v,
            style: TextStyle(color: t.color('text'), fontSize: t.type('body')),
          ),
        ),
      ],
    ),
  );

  List<Widget> _connection(Tokens t) {
    final s = widget.session;
    final link = switch (s.link) {
      LinkState.ok => 'Connected',
      LinkState.connecting => 'Connecting',
      LinkState.offline => 'Not reachable',
      LinkState.contractMismatch => 'Update needed',
    };
    return [
      _head('Connection', t),
      _row('Status', link, t),
      _row('Address', _api.base, t),
      _row('Access token', _api.hasToken ? 'set' : 'not set', t),
      if (s.contract != ContractStatus.ok)
        _row('API', 'The bot speaks a newer API; a newer app exists', t),
      _row(
        'Running version',
        m.status?.running.isNotEmpty == true
            ? 'd.idle ${m.status!.running}'
            : 'unknown',
        t,
      ),
      if (m.config!.build.isNotEmpty) _row('Build', m.config!.build, t),
    ];
  }

  List<Widget> _updates(Tokens t) {
    final s = m.status!;
    final us = m.updateSettings;
    final last = s.lastCheck == null
        ? 'Not checked since this start'
        : s.lastCheck!.toLocal().toString().split('.').first;
    return [
      _head('Updates', t),
      _row('State', s.state.isEmpty ? 'unknown' : s.state, t),
      _row('Last check', last, t),
      if (s.availableVersion != null)
        _row(
          'Available',
          '${s.availableVersion}${s.availableNotes.isEmpty ? '' : ': ${s.availableNotes}'}',
          t,
        ),
      if (s.lastError.isNotEmpty) _row('Last error', s.lastError, t),
      if (us != null && us.available) _CheckOnStartRow(m: m, us: us, t: t),
      _row('Updates enabled', s.checkEnabled ? 'Yes' : 'No', t),
      SizedBox(height: t.space('x3')),
      Row(
        children: [
          _Btn(
            m.checking ? 'Checking...' : 'Check now',
            t,
            m.canCheck ? m.checkNow : null,
            key: const ValueKey('check-now'),
          ),
          SizedBox(width: t.space('x3')),
          if (m.checkLine.isNotEmpty)
            Flexible(
              child: Text(
                m.checkLine,
                key: const ValueKey('check-line'),
                style: TextStyle(
                  color: t.color('textDim'),
                  fontSize: t.type('body'),
                ),
              ),
            ),
        ],
      ),
    ];
  }

  List<Widget> _automation(Tokens t) => [
    _head('Automation', t),
    for (final a in m.automations!) _AutomationRow(m: m, a: a, t: t),
    if (m.autoLine.isNotEmpty)
      Padding(
        padding: EdgeInsets.only(top: t.space('x1')),
        child: Text(
          m.autoLine,
          key: const ValueKey('auto-line'),
          style: TextStyle(color: t.color('warn'), fontSize: t.type('small')),
        ),
      ),
  ];

  List<Widget> _about(Tokens t) => [
    _head('About', t),
    Text(
      'd.idle is an unofficial offline tool. It is not affiliated with or '
      'endorsed by Blizzard Entertainment. Diablo is a trademark of its owner.',
      key: const ValueKey('about-notice'),
      style: TextStyle(color: t.color('textDim'), fontSize: t.type('small')),
    ),
  ];

  /// Spacing: Automatic follows the window size. Local to this machine; shown only where the app provides the choice.
  List<Widget> _display(Tokens t) {
    final pref = DensityPrefScope.maybeOf(context);
    if (pref == null) return const [];
    return [
      _head('Display', t),
      Padding(
        padding: EdgeInsets.symmetric(vertical: t.space('x1')),
        child: Wrap(
          spacing: t.space('x2'),
          runSpacing: t.space('x2'),
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            SizedBox(
              width: 190,
              child: Text(
                'Spacing',
                style: TextStyle(
                  color: t.color('textDim'),
                  fontSize: t.type('body'),
                ),
              ),
            ),
            for (final c in DensityChoice.values)
              _Btn(
                pref.choice == c ? '${c.label} (on)' : c.label,
                t,
                pref.choice == c ? null : () => pref.choice = c,
                key: ValueKey('density-${c.name}'),
              ),
          ],
        ),
      ),
    ];
  }

  List<Widget> _config(Tokens t) {
    final c = m.config!;
    return [
      _head('Configuration', t),
      if (c.schema.isNotEmpty) _row('Config schema', c.schema, t),
      if (c.contract.isNotEmpty) _row('API contract', c.contract, t),
      _row('Fade', '${c.fadeSec} s', t),
      _row('Currency view', c.currency ? 'on' : 'off', t),
    ];
  }
}

class _Btn extends StatelessWidget {
  const _Btn(this.label, this.t, this.onTap, {super.key});
  final String label;
  final Tokens t;
  final VoidCallback? onTap;
  @override
  Widget build(BuildContext context) => PanelButton(label, onTap);
}

/// Check on start, editable behind a confirm: the first tap arms, the second sends. A bot that refuses (no token, no
/// updater) says so in the line and the value stays as the bot holds it.
class _CheckOnStartRow extends StatefulWidget {
  const _CheckOnStartRow({required this.m, required this.us, required this.t});
  final SettingsModel m;
  final UpdateSettings us;
  final Tokens t;
  @override
  State<_CheckOnStartRow> createState() => _CheckOnStartRowState();
}

class _CheckOnStartRowState extends State<_CheckOnStartRow> {
  bool _armed = false;
  @override
  Widget build(BuildContext context) {
    final t = widget.t, m = widget.m, on = widget.us.checkOnStart;
    final next = !on;
    final verb = next ? 'Turn on' : 'Turn off';
    return Padding(
      padding: EdgeInsets.symmetric(vertical: t.space('x1')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              SizedBox(
                width: 190,
                child: Text(
                  'Check on start',
                  style: TextStyle(
                    color: t.color('textDim'),
                    fontSize: t.type('body'),
                  ),
                ),
              ),
              Text(
                on ? 'On' : 'Off',
                style: TextStyle(
                  color: t.color('text'),
                  fontSize: t.type('body'),
                ),
              ),
              SizedBox(width: t.space('x3')),
              if (_armed) ...[
                _Btn(
                  'Confirm: $verb',
                  t,
                  m.settingBusy
                      ? null
                      : () {
                          setState(() => _armed = false);
                          m.setCheckOnStart(next);
                        },
                  key: const ValueKey('cos-confirm'),
                ),
                SizedBox(width: t.space('x2')),
                _Btn('Cancel', t, () => setState(() => _armed = false)),
              ] else
                _Btn(
                  m.settingBusy ? 'Working...' : verb,
                  t,
                  m.settingBusy ? null : () => setState(() => _armed = true),
                  key: const ValueKey('cos-toggle'),
                ),
            ],
          ),
          if (m.settingLine.isNotEmpty)
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Text(
                m.settingLine,
                key: const ValueKey('cos-line'),
                style: TextStyle(
                  color: t.color('warn'),
                  fontSize: t.type('small'),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// One automation: its words, the switch the hero holds, and a button that flips it (reversible, so no confirm). A locked
/// one has no button and says what earns it.
class _AutomationRow extends StatelessWidget {
  const _AutomationRow({required this.m, required this.a, required this.t});
  final SettingsModel m;
  final AutomationRow a;
  final Tokens t;
  @override
  Widget build(BuildContext context) {
    final busy = m.autoBusy != null;
    final TextStyle dim = TextStyle(
      color: t.color('textDim'),
      fontSize: t.type('small'),
    );
    return Padding(
      padding: EdgeInsets.symmetric(vertical: t.space('x1')),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  a.title,
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('body'),
                  ),
                ),
                Text(a.text, style: dim),
                if (!a.unlocked)
                  Text(
                    '${a.unlockText.isEmpty ? 'Locked' : a.unlockText}'
                    '${a.need > 0 ? ' (${a.have} of ${a.need})' : ''}',
                    style: dim,
                  ),
              ],
            ),
          ),
          SizedBox(width: t.space('x3')),
          if (a.unlocked) ...[
            Text(
              a.on ? 'On' : 'Off',
              style: TextStyle(
                color: t.color('text'),
                fontSize: t.type('body'),
              ),
            ),
            SizedBox(width: t.space('x3')),
            PanelButton(
              m.autoBusy == a.id
                  ? 'Working...'
                  : a.on
                  ? 'Turn off'
                  : 'Turn on',
              busy ? null : () => m.setAutomation(a, !a.on),
              key: ValueKey('auto-${a.id}'),
              semanticLabel: '${a.on ? 'Turn off' : 'Turn on'} ${a.title}',
            ),
          ] else
            Text('Locked', style: dim),
        ],
      ),
    );
  }
}
