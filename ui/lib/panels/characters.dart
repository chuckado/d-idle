// Characters section: the save folder's heroes and which one the bot plays, with the player's verbs when the model
// carries a desk: switch, create, delete (the bot archives first) and restore. Data: GET /api/characters and
// /api/characters/rules, GET /api/plans?class=X; writes: POST /api/characters[/switch|/delete|/restore] (V charactersapi.go).
// Every refusal is the bot's own words.
import 'package:flutter/widgets.dart';

import '../state/panel_models.dart';
import '../layout/window_class.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class CharactersPanel extends StatefulWidget {
  const CharactersPanel({super.key, required this.model, this.desk});
  final CharactersModel model;

  /// Overrides the desk the model carries (tests); none at all means read-only.
  final CharactersDesk? desk;

  @override
  State<CharactersPanel> createState() => _CharactersPanelState();
}

class _CharactersPanelState extends State<CharactersPanel> {
  CharactersDesk? get _desk {
    final m = widget.model;
    return widget.desk ?? (m is CharactersReadModel ? m.desk : null);
  }

  @override
  void initState() {
    super.initState();
    _desk?.loadRules();
  }

  @override
  Widget build(BuildContext context) {
    final desk = _desk;
    return _Capped(
      child: (w) => SectionPage(
        maxWidth: w,
        title: 'Characters',
        children: [
          ModelBody<CharactersView>(
            model: widget.model,
            what: 'Characters',
            builder: (v) => Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (v.switching.isNotEmpty) Note(v.switching),
                if (desk != null && !v.canSwitch && v.why.isNotEmpty)
                  Note(v.why),
                if (v.rows.isEmpty)
                  const Note('No characters yet.')
                else
                  for (final r in v.rows)
                    _Row(
                      key: ValueKey('char-${r.name}'),
                      r: r,
                      v: v,
                      desk: desk,
                    ),
                if (v.deleted.isNotEmpty) ...[
                  const Heading('Deleted Characters'),
                  for (final a in v.deleted)
                    _Archived(
                      key: ValueKey('arch-${a.id}'),
                      a: a,
                      v: v,
                      desk: desk,
                    ),
                ],
                if (desk != null) _NewHero(v: v, desk: desk),
              ],
            ),
          ),
          if (desk != null)
            ListenableBuilder(
              listenable: desk,
              builder: (c, _) => desk.note.isEmpty
                  ? const SizedBox.shrink()
                  : Semantics(liveRegion: true, child: Note(desk.note)),
            ),
        ],
      ),
    );
  }
}

class _Row extends StatefulWidget {
  const _Row({super.key, required this.r, required this.v, required this.desk});
  final CharacterRow r;
  final CharactersView v;
  final CharactersDesk? desk;
  @override
  State<_Row> createState() => _RowState();
}

class _RowState extends State<_Row> {
  bool _asking = false;

  @override
  Widget build(BuildContext context) {
    final r = widget.r;
    final desk = widget.desk;
    final t = TokenScope.of(context);
    // The game's select screen reads "Level N Class", with Hardcore (and Dead) as the mode marker.
    final bits = [
      if (r.level > 0)
        'Level ${r.level} ${r.className}'.trim()
      else
        r.className,
      if (r.hardcore) 'Hardcore',
      if (r.died) 'Dead',
    ].where((x) => x.isNotEmpty).join(', ');
    // lastPlayed is an RFC 3339 stamp (V: charactersapi.go); only the date is shown.
    final played = r.lastPlayed.length >= 10
        ? 'last played ${r.lastPlayed.substring(0, 10)}'
        : '';
    return CardBox(
      label:
          '${r.name}${bits.isEmpty ? '' : ', $bits'}${r.active ? ', playing now' : ''}'
          '${played.isEmpty ? '' : ', $played'}',
      children: [
        Line(r.active ? '${r.name}  (playing now)' : r.name),
        if (bits.isNotEmpty) Line(bits, dim: true, small: true),
        if (played.isNotEmpty) Line(played, dim: true, small: true),
        if (r.damaged.isNotEmpty) Line(r.damaged, dim: true, small: true),
        if (desk != null && !r.active)
          ListenableBuilder(
            listenable: desk,
            builder: (c, _) => Padding(
              padding: EdgeInsets.only(top: t.space('x2')),
              child: Wrap(
                spacing: t.space('x2'),
                runSpacing: t.space('x2'),
                crossAxisAlignment: WrapCrossAlignment.center,
                children: _asking
                    ? [
                        Line(
                          'Delete ${r.name}? This cannot be undone here.',
                          small: true,
                        ),
                        PanelButton(
                          'Yes',
                          desk.busy
                              ? null
                              : () {
                                  setState(() => _asking = false);
                                  desk.delete(r.name, r.name);
                                },
                          danger: true,
                          semanticLabel: 'Yes, delete ${r.name}',
                        ),
                        PanelButton(
                          'No',
                          () => setState(() => _asking = false),
                          semanticLabel: 'Do not delete ${r.name}',
                        ),
                      ]
                    : [
                        if (widget.v.canSwitch)
                          PanelButton(
                            'Play',
                            desk.busy ? null : () => desk.switchTo(r.name),
                            semanticLabel: 'Switch to ${r.name}',
                          ),
                        if (widget.v.canDelete)
                          PanelButton(
                            'Delete Character',
                            desk.busy
                                ? null
                                : () => setState(() => _asking = true),
                            danger: true,
                            semanticLabel: 'Delete ${r.name}',
                          ),
                      ],
              ),
            ),
          ),
      ],
    );
  }
}

class _Archived extends StatelessWidget {
  const _Archived({
    super.key,
    required this.a,
    required this.v,
    required this.desk,
  });
  final ArchiveRow a;
  final CharactersView v;
  final CharactersDesk? desk;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final bits = [
      if (a.className.isNotEmpty) a.className,
      if (a.level > 0) 'level ${a.level}',
    ].join(', ');
    return CardBox(
      label: '${a.name}, deleted${bits.isEmpty ? '' : ', $bits'}',
      children: [
        Line(a.name),
        if (bits.isNotEmpty) Line(bits, dim: true, small: true),
        if (desk != null && v.canRestore)
          ListenableBuilder(
            listenable: desk!,
            builder: (c, _) => Padding(
              padding: EdgeInsets.only(top: t.space('x2')),
              child: PanelButton(
                'Restore',
                desk!.busy ? null : () => desk!.restore(a),
                semanticLabel: 'Restore ${a.name}',
              ),
            ),
          ),
      ],
    );
  }
}

/// Name, class (the bot's list), plan (the bot's list for that class) and hardcore when the bot supports it.
class _NewHero extends StatefulWidget {
  const _NewHero({required this.v, required this.desk});
  final CharactersView v;
  final CharactersDesk desk;
  @override
  State<_NewHero> createState() => _NewHeroState();
}

class _NewHeroState extends State<_NewHero> {
  final _name = TextEditingController();
  final _focus = FocusNode();
  String _class = '', _plan = '';
  bool _hardcore = false;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _focus.dispose();
    super.dispose();
  }

  Future<void> _pickClass(({String id, String name}) c) async {
    setState(() {
      _class = c.id;
      _plan = '';
    });
    await widget.desk.loadPlans(c.name);
    if (!mounted) return;
    // The bot names its default plan; the player may pick another.
    for (final p in widget.desk.plans) {
      if (p.isDefault) setState(() => _plan = p.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final d = widget.desk;
    if (!widget.v.canCreate) return const SizedBox.shrink();
    final gap = t.space('x2');
    return ListenableBuilder(
      listenable: d,
      builder: (c, _) {
        final rules = d.rules;
        final name = _name.text.trim();
        final ready = name.isNotEmpty && _class.isNotEmpty && !d.busy;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Heading('Create New Character'),
            Container(
              padding: EdgeInsets.all(gap),
              decoration: BoxDecoration(
                border: Border.all(color: t.color('line')),
                borderRadius: BorderRadius.circular(t.radius('sm')),
              ),
              child: Semantics(
                label: 'Name of the new character',
                textField: true,
                child: EditableText(
                  key: const ValueKey('new-name'),
                  controller: _name,
                  focusNode: _focus,
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('body'),
                  ),
                  cursorColor: t.color('gold'),
                  backgroundCursorColor: t.color('textDim'),
                  selectionColor: t.color('gold').withValues(alpha: 0.35),
                ),
              ),
            ),
            if (rules != null && rules.nameRule.isNotEmpty)
              Line('Character Name: ${rules.nameRule}', dim: true, small: true),
            if (rules != null && rules.classes.isNotEmpty) ...[
              const Heading('Class'),
              Wrap(
                spacing: gap,
                runSpacing: gap,
                children: [
                  for (final cl in rules.classes)
                    PanelButton(
                      cl.id == _class ? '${cl.name} (chosen)' : cl.name,
                      () => _pickClass(cl),
                      semanticLabel: cl.id == _class
                          ? '${cl.name}, chosen'
                          : 'Class ${cl.name}',
                    ),
                ],
              ),
            ],
            if (d.plans.isNotEmpty) ...[
              const Heading('Plan'),
              Wrap(
                spacing: gap,
                runSpacing: gap,
                children: [
                  for (final p in d.plans)
                    PanelButton(
                      p.id == _plan ? '${p.name} (chosen)' : p.name,
                      () => setState(() => _plan = p.id),
                      semanticLabel: p.id == _plan
                          ? 'Plan ${p.name}, chosen'
                          : 'Plan ${p.name}',
                    ),
                ],
              ),
            ],
            Padding(
              padding: EdgeInsets.only(top: gap),
              child: Wrap(
                spacing: gap,
                runSpacing: gap,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (rules?.hardcore ?? false)
                    PanelButton(
                      _hardcore
                          ? 'Hardcore Character: on'
                          : 'Hardcore Character: off',
                      () => setState(() => _hardcore = !_hardcore),
                      semanticLabel: _hardcore
                          ? 'Hardcore is on'
                          : 'Hardcore is off',
                    ),
                  PanelButton(
                    'OK',
                    ready
                        ? () async {
                            final ok = await d.create(
                              name: name,
                              cls: _class,
                              plan: _plan,
                              hardcore: _hardcore,
                            );
                            if (ok && mounted) _name.clear();
                          }
                        : null,
                    semanticLabel: 'Create the character',
                  ),
                ],
              ),
            ),
          ],
        );
      },
    );
  }
}

/// Centred and capped by the window class (card uirespsections), like builds.dart. A bare host with unbounded width
/// keeps the old 760 px column.
class _Capped extends StatelessWidget {
  const _Capped({required this.child});
  final Widget Function(double maxWidth) child;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (c, box) {
      if (!box.maxWidth.isFinite) return child(760);
      final cap =
          contentCap(WindowClassScope.of(c), ContentKind.cards) ??
          double.infinity;
      final width = box.maxWidth < cap ? box.maxWidth : cap;
      return Align(
        alignment: Alignment.topCenter,
        child: SizedBox(width: width, child: child(width)),
      );
    },
  );
}
