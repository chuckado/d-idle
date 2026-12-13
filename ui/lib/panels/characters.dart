// Characters section (read-only): the save folder's heroes and which one the bot plays. Data: GET /api/characters.
// Create, switch, delete and restore are answer-route actions and are not offered here.
import 'package:flutter/widgets.dart';

import '../state/panel_models.dart';
import 'section_bits.dart';

class CharactersPanel extends StatelessWidget {
  const CharactersPanel({super.key, required this.model});
  final CharactersModel model;

  @override
  Widget build(BuildContext context) => SectionPage(
    title: 'Characters',
    children: [
      ModelBody<CharactersView>(
        model: model,
        what: 'Characters',
        builder: (v) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (v.switching.isNotEmpty) Note(v.switching),
            if (v.rows.isEmpty)
              const Note('No characters yet.')
            else
              for (final r in v.rows) _Row(r: r),
            if (v.archived > 0)
              Note('${v.archived} deleted, restorable from the bot.'),
          ],
        ),
      ),
    ],
  );
}

class _Row extends StatelessWidget {
  const _Row({required this.r});
  final CharacterRow r;
  @override
  Widget build(BuildContext context) {
    final bits = [
      r.className,
      if (r.level > 0) 'level ${r.level}',
      if (r.hardcore) 'hardcore',
      if (r.died) 'died',
    ].where((x) => x.isNotEmpty).join(', ');
    return CardBox(
      label: '${r.name}, $bits${r.active ? ', playing now' : ''}',
      children: [
        Line(r.active ? '${r.name}  (playing now)' : r.name),
        Line(bits, dim: true, small: true),
        if (r.damaged.isNotEmpty) Line(r.damaged, dim: true, small: true),
      ],
    );
  }
}
