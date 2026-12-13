import 'dart:async';
import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/data/session.dart';
import 'package:didle_ui/data/sse.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/state/alerts_model.dart';
import 'package:didle_ui/state/journal_model.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/state/read_model.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';

import 'live_support.dart';

Tokens testTokens() =>
    Tokens.parse(File('assets/tokens.json').readAsStringSync());

class FakeQuests extends QuestsModel {
  FakeQuests() : super(null);
  bool started = false;
  @override
  Future<void> run() async => started = true;
}

class FakeAlerts extends AlertsModel {
  FakeAlerts() : super(null);
  @override
  Future<void> run() async {}
}

class FakeJournal extends JournalModel {
  FakeJournal() : super(null);
  @override
  Future<void> run() async {}
}

class FakeRead<T> extends ReadModel<T> {
  FakeRead(T Function(Map<String, dynamic>) parse)
    : super(null, path: '', topics: const {}, parse: parse);
  @override
  Future<void> run() async {}
}

class FakeVault extends VaultModel {
  FakeVault() : super(null);
  bool started = false;
  @override
  Future<void> run() async => started = true;
}

/// A [Session] whose config reply and SSE signals the test drives.
class FakeWire {
  FakeWire({String contract = '1.4', String min = '1.0'})
    : cfg = ApiConfig({'contract': contract, 'contractMin': min}) {
    session = Session(
      ApiClient('http://127.0.0.1:1'),
      retry: const Duration(milliseconds: 5),
      config: () async => cfg,
      events: () => sig.stream,
    );
  }
  ApiConfig cfg;
  final sig = StreamController<SseSignal>.broadcast();
  late final Session session;
  final changes = <Change>[];
}

Services testServices({FakeWire? wire, FakeVault? vault, FakeQuests? quests}) {
  final w = wire ?? FakeWire();
  final base = TestBase()..load();
  final v = vault ?? FakeVault();
  return Services(
    api: w.session.api,
    session: w.session,
    live: base,
    liveVm: LiveViewModel(base, FakeLiveApi()),
    makeVault: () => v,
    makeQuests: () => quests ?? FakeQuests(),
    makeAlerts: FakeAlerts.new,
    makeJournal: FakeJournal.new,
    makeLoadout: () => FakeRead<LoadoutView>(LoadoutView.new),
    makeCodex: () => FakeRead<CodexView>(CodexView.new),
    makeCharacters: () => FakeRead<CharactersView>(CharactersView.new),
    makeCommands: () => FakeRead<CommandsView>(CommandsView.new),
  );
}
