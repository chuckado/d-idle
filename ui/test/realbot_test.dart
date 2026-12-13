// Replies recorded from a real bot on the builder (Proving Ground scenario board.sm.stop-cascades, Paladin, seed 11,
// 2026-12-13, watch API on loopback with the scenario token; card uifinal). The tests run the app's own parsers and
// panels over them: what shows real data, what is empty by the bot's own words.
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:didle_ui/panels/settings.dart';
import 'package:didle_ui/panels/hero_panel.dart';
import 'package:didle_ui/state/alerts_model.dart';
import 'package:didle_ui/state/health_model.dart';
import 'package:didle_ui/state/journal_model.dart';
import 'package:didle_ui/state/progress_model.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';
import 'panels_test.dart' show pump;

void main() {
  test('hero, glance, uptime from a real bot', () {
    final h = HeroStatus(fixture('hero_real'));
    expect(
      (h.known, h.name, h.cls, h.level),
      (true, 'Pgboardsmsp11', 'Paladin', 17),
    );
    expect((h.life, h.maxLife, h.gold, h.stashGold), (84, 211, 3000, 201));
    expect(h.area, 'Outer Cloister');
    expect(h.activity, 'Walking to Cathedral');
    expect(h.xpFrac, closeTo(0.163, 0.002));
    final g = Glance(fixture('glance_real'));
    expect((g.tone, g.word), ('ok', 'Walking'));
    expect(g.needs.single.text, 'Den of Evil is ready: Start');
    expect(Uptime(fixture('uptime_real')).deaths, 0);
  });

  testWidgets('the hero panel shows the real reply', (tester) async {
    final m = TestBase()
      ..seed(
        HeroStatus(fixture('hero_real')),
        Glance(fixture('glance_real')),
        Uptime(fixture('uptime_real')),
      );
    await pump(tester, HeroPanel(model: m));
    expect(find.text('Walking to Cathedral'), findsOneWidget);
    expect(find.text('Gold 3000  -  stash 201  -  deaths 0'), findsOneWidget);
    expect(find.text('- Den of Evil is ready: Start'), findsOneWidget);
  });

  test('health strip and progress from a real bot', () {
    final hm = HealthModel.from(fixture('glance_real'), fixture('hero_real'));
    expect(hm.lights.map((l) => l.word).toList(), [
      '84/211',
      'unknown',
      'unknown',
      'None',
      'No potions',
    ]);
    expect(hm.defense, 10);
    expect(hm.damage, (2, 7));
    expect(hm.resists.length, 4);
    final p = ProgressView.from(
      fixture('history_real'),
      fixture('points_real'),
    );
    expect(p.hasSeries, true);
    expect(p.gained, 11267);
    expect((p.statPoints, p.skillPoints), (0, 0));
  });

  test('quests, journal, alerts, vault, config from a real bot', () {
    final q = Quests(fixture('quests_real'));
    expect((q.enabled, q.mode, q.difficulty), (true, 'train', 'normal'));
    expect(q.stripKind, 'offer');
    expect(q.quests.first.id, 'den_of_evil');
    expect(q.quests.first.chunks.first.state, 'ready');
    final b = QuestBoard(fixture('quests_real'));
    expect(b.offerTitle, 'Den of Evil');
    expect(b.meterLine, startsWith('Training toward Sisters'));
    expect(b.needs.single.actions.single.post, '/api/quests/den_of_evil/start');
    final j = JournalView(fixture('journal_real'));
    expect((j.total, j.lines.length), (10, 10));
    expect(j.lines.last.text, startsWith('Charsi keeps tapping'));
    final a = AlertsView(fixture('alerts_real'));
    expect(a.open, false);
    expect(a.rows, isEmpty);
    expect(a.title, 'Alerts and pings');
    final v = Vault(fixture('vault_real'));
    expect((v.mode, v.exists, v.capacity), ('on', false, 400));
    expect(v.items, isEmpty);
    final c = ConfigSummary(fixture('config_real'));
    expect((c.contract, c.answerPort, c.currency), ('1.5', 9301, true));
  });

  test('replies of the Start verb and of the updater route on a real bot', () {
    // V: POST /api/quests/den_of_evil/start {"chunk":"clear_den"} to the answer port, bearer token, 2026-12-13.
    final start = ActionReply.parse(200, {
      'ok': true,
      'reason': 'Den of Evil started.',
      'quest': 'den_of_evil',
      'chunk': 'clear_den',
      'state': 'accepted',
    });
    expect((start.ok, start.reason), (true, 'Den of Evil started.'));
    // V: POST /api/update/setting on a bare bot (no updater) answers 404 {"ok":false,"code":"route"}.
    final tog = ActionReply.parse(404, {
      'ok': false,
      'code': 'route',
      'error': 'no such route',
    });
    expect((tog.ok, tog.code, tog.reason), (false, 'route', 'no such route'));
  });
}
