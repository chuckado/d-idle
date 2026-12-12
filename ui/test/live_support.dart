import 'dart:async';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:didle_ui/state/live_model.dart';

import 'fixtures.dart';

/// A LiveModel whose link and data the test sets directly (no network).
class TestBase extends LiveModel {
  TestBase() : super(ApiClient('http://127.0.0.1:1'));
  void set(LinkState l, {String err = '', HeroStatus? hero}) {
    link = l;
    error = err;
    if (hero != null) this.hero = hero;
    notifyListeners();
  }

  void load() => seed(
    HeroStatus(fixture('hero')),
    Glance(fixture('glance')),
    Uptime(fixture('uptime')),
  );
}

class FakeLiveApi implements LiveApi {
  FakeLiveApi({this.token = true, this.logSeq = 0});
  bool token;
  int logSeq;
  Map<String, dynamic> questJson = fixture('quests_running');
  Map<String, dynamic> logJson = fixture('log_now');
  final posted = <Verb>[];
  final logSince = <int>[];
  bool questsFail = false;

  @override
  bool get hasToken => token;
  @override
  Future<QuestBoard> quests() async {
    if (questsFail) throw StateError('quests down');
    return QuestBoard(questJson);
  }

  @override
  Future<LogPage> log(String tab, {int since = 0}) async {
    logSince.add(since);
    return LogPage({...logJson, if (logSeq > 0) 'seq': logSeq});
  }

  @override
  Future<List<NeedRow>> needs() async => [
    for (final n in fixture('glance')['needs'] as List)
      NeedRow(n as Map<String, dynamic>),
  ];

  @override
  Future<void> post(Verb v) async => posted.add(v);
}
