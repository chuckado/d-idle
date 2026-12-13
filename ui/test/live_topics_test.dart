// One `change` event re-reads only what its topic affects (card uifixes): GETs counted per topic across LiveModel
// (hero, glance, uptime) and LiveViewModel (quests, log, needs).
import 'dart:async';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/data/sse.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';
import 'wire_support.dart';

class CountApi extends ApiClient {
  CountApi() : super('http://127.0.0.1:1');
  final gets = <String>[];
  @override
  Future<HeroStatus> hero() async {
    gets.add('hero');
    return HeroStatus(fixture('hero'));
  }

  @override
  Future<Glance> glance() async {
    gets.add('glance');
    return Glance(fixture('glance'));
  }

  @override
  Future<Uptime> uptime() async {
    gets.add('uptime');
    return Uptime(fixture('uptime'));
  }
}

class CountLive extends FakeLiveApi {
  CountLive(this.gets);
  final List<String> gets;
  @override
  Future<QuestBoard> quests() {
    gets.add('quests');
    return super.quests();
  }

  @override
  Future<LogPage> log(String tab, {int since = 0}) {
    gets.add('log');
    return super.log(tab, since: since);
  }

  @override
  Future<List<NeedRow>> needs() {
    gets.add('needs');
    return super.needs();
  }
}

Future<void> settle() =>
    Future<void>.delayed(const Duration(milliseconds: 600));

void main() {
  Future<List<String>> after(List<String> topics) async {
    final w = FakeWire();
    final api = CountApi();
    final base = LiveModel(api, session: w.session);
    final vm = LiveViewModel(base, CountLive(api.gets));
    addTearDown(() {
      vm.dispose();
      base.dispose();
      w.sig.close();
    });
    unawaited(base.run());
    unawaited(w.session.run());
    await Future<void>.delayed(
      const Duration(milliseconds: 50),
    ); // the stream listens after the config read
    w.sig.add(const SseHello(1, gap: false, resumed: true));
    await settle();
    api.gets.clear();
    w.sig.add(SseChange(2, topics));
    await settle();
    return [...api.gets]..sort();
  }

  test('a vault change costs no request', () async {
    expect(await after(['vault']), isEmpty);
  });
  test('a quests change reads the quest board only', () async {
    expect(await after(['quests']), ['quests']);
  });
  test('an alerts change reads the needs only', () async {
    expect(await after(['alerts']), ['needs']);
  });
  test(
    'a glance change reads glance, uptime, feed and needs, not the hero',
    () async {
      expect(await after(['glance']), ['glance', 'log', 'needs', 'uptime']);
    },
  );
  test('a hero change reads the hero and refreshes the view once', () async {
    expect(await after(['hero']), ['hero', 'log', 'needs', 'quests']);
  });
}
