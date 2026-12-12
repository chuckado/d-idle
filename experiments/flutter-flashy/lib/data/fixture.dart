// The slice's data, parsed from the fixture JSON the bot's API would serve. Plain immutable records.
import 'dart:convert';

class HeroStatus {
  HeroStatus(Map<String, dynamic> j)
    : name = j['name'],
      cls = j['class'],
      clvl = j['clvl'],
      life = j['life'],
      maxLife = j['maxLife'],
      mana = j['mana'],
      maxMana = j['maxMana'],
      xp = j['xp'],
      xpLevel = j['xpLevel'],
      xpNext = j['xpNext'],
      area = j['area'],
      kills = j['kills'],
      gold = j['gold'],
      stashGold = j['stashGold'],
      deaths = j['deaths'],
      state = j['state'],
      activity = j['activity'];
  final String name, cls, area, state, activity;
  final int clvl,
      life,
      maxLife,
      mana,
      maxMana,
      xp,
      xpLevel,
      xpNext,
      kills,
      gold,
      stashGold,
      deaths;
  double get xpFrac => (xp - xpLevel) / (xpNext - xpLevel);
}

class Item {
  Item(Map<String, dynamic> j)
    : name = j['name'],
      quality = j['quality'],
      kind = j['kind'],
      identified = j['identified'],
      ethereal = j['ethereal'],
      pinned = j['pinned'],
      ilvl = j['ilvl'];
  final String name, quality, kind;
  final bool identified, ethereal, pinned;
  final int ilvl;
}

enum QuestState { ready, running, held, done }

class Quest {
  Quest(Map<String, dynamic> j)
    : title = j['title'],
      act = j['act'],
      state = QuestState.values.byName(j['state']),
      giver = j['giver'],
      note = j['note'],
      steps = List<String>.from(j['steps']),
      at = j['at'];
  final String title, giver, note;
  final int act, at;
  final QuestState state;
  final List<String> steps;
}

class LogLine {
  LogLine(List<dynamic> l) : time = l[0], kind = l[1], text = l[2];
  final String time, kind, text;
}

class ItemTip {
  ItemTip(Map<String, dynamic> j)
    : name = j['name'],
      quality = j['quality'],
      base = j['base'],
      lines = [for (final l in j['lines']) (l[0] as String, l[1] as String)];
  final String name, quality, base;
  final List<(String, String)> lines;
}

class Fixture {
  Fixture._(Map<String, dynamic> j)
    : raw = j,
      hero = HeroStatus(j['hero']),
      info = j['questStrip']['info'],
      readyText = j['questStrip']['readyText'],
      queue = List<String>.from(j['orders']['queue']),
      verbs = List<String>.from(j['orders']['verbs']),
      log = [for (final l in j['log']) LogLine(l)],
      quests = [for (final q in j['quests']) Quest(q)],
      tooltipIndex = j['tooltipIndex'],
      tooltip = ItemTip(j['tooltip']),
      kept = j['vault']['count'],
      capacity = j['vault']['capacity'],
      cells = j['vault']['cells'],
      items = [for (final i in j['vault']['items']) Item(i)];

  factory Fixture.parse(String s) => Fixture._(jsonDecode(s));

  /// A copy whose hero and vault items come from the real API replies (watch.hero/1, watch.vault/1).
  /// The API has no deaths counter and no clvl key (it says `level`); kills come from the goal block.
  Fixture withLive(Map<String, dynamic> hero, Map<String, dynamic> vault) {
    final j = Map<String, dynamic>.from(raw);
    final h = Map<String, dynamic>.from(raw['hero']);
    final goal = (hero['goal'] as Map?) ?? const {};
    h
      ..['name'] = hero['name']
      ..['class'] = hero['class']
      ..['clvl'] = hero['level']
      ..['life'] = hero['life']
      ..['maxLife'] = hero['maxLife']
      ..['mana'] = hero['mana']
      ..['maxMana'] = hero['maxMana']
      ..['xp'] = hero['xp']
      ..['xpLevel'] = hero['xpLevel']
      ..['xpNext'] = hero['xpNext']
      ..['area'] = hero['area']
      ..['kills'] = goal['kills'] ?? 0
      ..['gold'] = hero['gold']
      ..['stashGold'] = hero['stashGold']
      ..['state'] = hero['stateLabel'] ?? hero['state']
      ..['activity'] = hero['activity'];
    j['hero'] = h;
    final v = Map<String, dynamic>.from(raw['vault']);
    final cap = (vault['capacity'] as Map?) ?? const {};
    v['count'] = cap['count'] ?? vault['total'];
    v['capacity'] = cap['capacity'] ?? v['capacity'];
    v['items'] = [
      for (final i in (vault['items'] as List))
        {
          'name': i['name'],
          'quality': i['quality'] ?? 'normal',
          'kind': i['kind'] ?? 'jewel',
          'identified': i['identified'] ?? true,
          'ethereal': i['ethereal'] ?? false,
          'pinned': i['pinned'] ?? false,
          'ilvl': i['ilvl'] ?? 1,
        },
    ];
    return Fixture._(j);
  }

  final Map<String, dynamic> raw;
  final HeroStatus hero;
  final String info, readyText;
  final List<String> queue, verbs;
  final List<LogLine> log;
  final List<Quest> quests;
  final int tooltipIndex, kept, capacity, cells;
  final ItemTip tooltip;
  final List<Item> items;

  /// The grid shows [cells] entries; the 140 fixture items repeat to fill it.
  Item cell(int i) => items[i % items.length];
}
