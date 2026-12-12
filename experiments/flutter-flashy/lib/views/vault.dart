// VAULT: tabs, actions, a virtualised grid of 2000 items with rarity colours and a hover tooltip.
import 'package:material_ui/material_ui.dart';

import '../data/fixture.dart';
import '../effects/budget.dart';
import '../effects/glow.dart';
import '../theme/tokens.dart';
import '../widgets/common.dart';
import '../widgets/icons.dart';

const _cols = 10;
const _rowExtent = 108.0;
const _gap = 8.0;

enum _Tab { all, weapons, armor, jewelry, jewels }

_Tab _tabOf(String kind) => switch (kind) {
  'sword' || 'axe' || 'bow' => _Tab.weapons,
  'shield' || 'helm' || 'boots' || 'gloves' => _Tab.armor,
  'ring' || 'amulet' => _Tab.jewelry,
  _ => _Tab.jewels,
};

class VaultView extends StatefulWidget {
  const VaultView({super.key, required this.fx, this.firstRow = 0});
  final Fixture fx;
  final int firstRow;

  @override
  State<VaultView> createState() => _VaultViewState();
}

class _Hover {
  const _Hover(this.index, this.rect);
  final int index;
  final Rect rect;
}

class _VaultViewState extends State<VaultView> {
  late final _scroll = ScrollController(
    initialScrollOffset: widget.firstRow * (_rowExtent + _gap),
  );
  final _hover = ValueNotifier<_Hover?>(null);
  final _stackKey = GlobalKey();
  _Tab _tab = _Tab.all;

  @override
  void dispose() {
    _scroll.dispose();
    _hover.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final fx = widget.fx;
    final counts = {for (final tab in _Tab.values) tab: 0};
    var unid = 0;
    for (var i = 0; i < fx.cells; i++) {
      final it = fx.cell(i);
      counts[_tabOf(it.kind)] = counts[_tabOf(it.kind)]! + 1;
      if (!it.identified) unid++;
    }
    counts[_Tab.all] = fx.cells;
    return Padding(
      padding: const EdgeInsets.fromLTRB(Space.x6, Space.x5, Space.x6, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Semantics(
                header: true,
                child: Text(
                  'Vault',
                  style: Txt.title.copyWith(color: t.text, fontSize: 26),
                ),
              ),
              const SizedBox(width: Space.x4),
              Padding(
                padding: const EdgeInsets.only(bottom: 3),
                child: Text(
                  '${thousands(fx.cells)} items · $unid not identified',
                  style: Txt.body.copyWith(color: t.textDim),
                ),
              ),
              const Spacer(),
              SizedBox(
                width: 240,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      children: [
                        Text(
                          'STASH SPACE',
                          style: Txt.label.copyWith(color: t.textMute),
                        ),
                        const Spacer(),
                        Text(
                          '${fx.kept} / ${fx.capacity}',
                          style: Txt.numS.copyWith(color: t.text),
                        ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    Meter(
                      frac: fx.kept / fx.capacity,
                      from: const Color(0xFF3E7A47),
                      to: t.good,
                      height: 6,
                      label: 'Stash space',
                    ),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: Space.x4),
          Row(
            children: [
              for (final tab in _Tab.values) ...[
                _TabPill(
                  label: _tabLabel(tab),
                  count: counts[tab]!,
                  selected: tab == _tab,
                  onTap: () => setState(() => _tab = tab),
                ),
                const SizedBox(width: Space.x2),
              ],
              const Spacer(),
              DButton(
                'Identify ($unid)',
                icon: Glyph.sparkle,
                kind: ButtonKind.primary,
                onPressed: () {},
              ),
              const SizedBox(width: Space.x2),
              DButton('Sell junk', icon: Glyph.sell, onPressed: () {}),
              const SizedBox(width: Space.x2),
              DButton('Tidy', icon: Glyph.tidy, onPressed: () {}),
            ],
          ),
          const SizedBox(height: Space.x4),
          Expanded(
            child: Stack(
              key: _stackKey,
              clipBehavior: Clip.none,
              children: [
                Scrollbar(
                  controller: _scroll,
                  child: GridView.builder(
                    controller: _scroll,
                    padding: const EdgeInsets.only(
                      right: Space.x4,
                      bottom: Space.x6,
                    ),
                    gridDelegate:
                        const SliverGridDelegateWithFixedCrossAxisCount(
                          crossAxisCount: _cols,
                          mainAxisExtent: _rowExtent,
                          mainAxisSpacing: _gap,
                          crossAxisSpacing: _gap,
                        ),
                    itemCount: fx.cells,
                    itemBuilder: (context, i) => _ItemCell(
                      key: ValueKey('cell-$i'),
                      item: i == fx.tooltipIndex ? _tipItem(fx) : fx.cell(i),
                      hovered: _hover,
                      index: i,
                      onHover: (rect) =>
                          _hover.value = rect == null ? null : _Hover(i, rect),
                      stackKey: _stackKey,
                    ),
                  ),
                ),
                ValueListenableBuilder(
                  valueListenable: _hover,
                  builder: (context, h, _) => h == null
                      ? const SizedBox.shrink()
                      : _placeTip(context, h),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Item _tipItem(Fixture fx) => fx.cell(fx.tooltipIndex);

  Widget _placeTip(BuildContext context, _Hover h) {
    final box = _stackKey.currentContext!.findRenderObject() as RenderBox;
    const w = 300.0;
    final right = h.rect.right + Space.x3;
    final left = right + w > box.size.width
        ? h.rect.left - Space.x3 - w
        : right;
    final fx = widget.fx;
    final tip = h.index == fx.tooltipIndex ? fx.tooltip : null;
    return Positioned(
      left: left,
      top: (h.rect.top - Space.x2).clamp(0, box.size.height - 260),
      width: w,
      child: IgnorePointer(
        child: _glowed(context, fx.cell(h.index), tip, h.index),
      ),
    );
  }

  /// The tooltip with its rarity glow (magic and above) and a short entrance; plain items get neither.
  Widget _glowed(BuildContext context, Item item, ItemTip? tip, int index) {
    final r = rarityOf(tip?.quality ?? item.quality);
    final reduced = BudgetScope.of(context).reduced;
    Widget w = ItemTooltip(item: item, rich: tip);
    if (hasGlow(r)) w = RarityGlow(rarity: r, child: w);
    return TipEntrance(key: ValueKey('tip-$index'), instant: reduced, child: w);
  }

  static String _tabLabel(_Tab t) => switch (t) {
    _Tab.all => 'All',
    _Tab.weapons => 'Weapons',
    _Tab.armor => 'Armor',
    _Tab.jewelry => 'Rings & amulets',
    _Tab.jewels => 'Jewels & runes',
  };
}

class _TabPill extends StatefulWidget {
  const _TabPill({
    required this.label,
    required this.count,
    required this.selected,
    required this.onTap,
  });
  final String label;
  final int count;
  final bool selected;
  final VoidCallback onTap;

  @override
  State<_TabPill> createState() => _TabPillState();
}

class _TabPillState extends State<_TabPill> {
  bool _hover = false;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final sel = widget.selected;
    return Semantics(
      button: true,
      selected: sel,
      label: '${widget.label}, ${widget.count} items',
      excludeSemantics: true,
      child: MouseRegion(
        cursor: SystemMouseCursors.click,
        onEnter: (_) => setState(() => _hover = true),
        onExit: (_) => setState(() => _hover = false),
        child: GestureDetector(
          onTap: widget.onTap,
          child: AnimatedContainer(
            duration: const Duration(milliseconds: 140),
            height: 36,
            padding: const EdgeInsets.only(left: Space.x4, right: Space.x2),
            decoration: BoxDecoration(
              color: sel
                  ? t.gold.withValues(alpha: 0.16)
                  : (_hover
                        ? const Color(0xFF221D18)
                        : const Color(0xFF171410)),
              borderRadius: BorderRadius.circular(Radii.pill),
              border: Border.all(
                color: sel ? t.gold.withValues(alpha: 0.7) : t.line,
              ),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  widget.label,
                  style: Txt.button.copyWith(
                    color: sel ? t.goldBright : t.textDim,
                  ),
                ),
                const SizedBox(width: Space.x2),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 7,
                    vertical: 3,
                  ),
                  decoration: BoxDecoration(
                    color: sel ? t.gold.withValues(alpha: 0.22) : t.inset,
                    borderRadius: BorderRadius.circular(Radii.pill),
                  ),
                  child: Text(
                    thousands(widget.count),
                    style: Txt.numS.copyWith(
                      fontSize: 11,
                      color: sel ? t.goldBright : t.textMute,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _ItemCell extends StatelessWidget {
  const _ItemCell({
    super.key,
    required this.item,
    required this.hovered,
    required this.index,
    required this.onHover,
    required this.stackKey,
  });
  final Item item;
  final ValueNotifier<_Hover?> hovered;
  final int index;
  final void Function(Rect?) onHover;
  final GlobalKey stackKey;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final r = rarityOf(item.quality);
    final rc = t.rarity(r);
    final fancy = r.index >= Rarity.magic.index;
    return MouseRegion(
      onEnter: (_) {
        final me = context.findRenderObject() as RenderBox;
        final stack = stackKey.currentContext!.findRenderObject() as RenderBox;
        final o = me.localToGlobal(Offset.zero, ancestor: stack);
        onHover(o & me.size);
      },
      onExit: (_) {
        if (hovered.value?.index == index) onHover(null);
      },
      child: Semantics(
        label:
            '${item.name}, ${item.quality}${item.identified ? '' : ', not identified'}${item.ethereal ? ', ethereal' : ''}',
        button: true,
        excludeSemantics: true,
        child: ValueListenableBuilder(
          valueListenable: hovered,
          builder: (context, h, child) {
            final on = h?.index == index;
            return AnimatedContainer(
              duration: const Duration(milliseconds: 120),
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(Radii.md),
                gradient: RadialGradient(
                  center: const Alignment(0, -0.35),
                  radius: 0.9,
                  colors: [
                    fancy
                        ? Color.alphaBlend(
                            rc.withValues(alpha: on ? 0.2 : 0.1),
                            const Color(0xFF1D1915),
                          )
                        : const Color(0xFF1D1915),
                    const Color(0xFF13110E),
                  ],
                ),
                border: Border.all(
                  color: on
                      ? rc.withValues(alpha: 0.9)
                      : (fancy ? rc.withValues(alpha: 0.28) : t.line),
                ),
                boxShadow: on
                    ? [
                        BoxShadow(
                          color: rc.withValues(alpha: 0.35),
                          blurRadius: 14,
                        ),
                      ]
                    : null,
              ),
              child: child,
            );
          },
          child: Stack(
            children: [
              Positioned.fill(
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(6, 12, 6, 6),
                  child: Column(
                    children: [
                      GlyphIcon(
                        glyphForKind(item.kind),
                        size: 36,
                        color: item.identified ? rc : t.textMute,
                        fill: true,
                      ),
                      const Spacer(),
                      Text(
                        item.identified
                            ? item.name
                            : 'Unidentified ${item.kind}',
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        textAlign: TextAlign.center,
                        style: Txt.tiny.copyWith(
                          color: item.identified ? rc : t.textDim,
                          height: 1.2,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              if (!item.identified)
                Positioned(
                  left: 5,
                  top: 5,
                  child: Container(
                    width: 16,
                    height: 16,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: t.warn,
                    ),
                    child: Text(
                      '?',
                      style: Txt.label.copyWith(
                        color: t.onGold,
                        fontSize: 10.5,
                      ),
                    ),
                  ),
                ),
              if (item.pinned)
                Positioned(
                  right: 5,
                  top: 5,
                  child: GlyphIcon(
                    Glyph.star,
                    size: 13,
                    color: t.goldBright,
                    fill: true,
                  ),
                ),
              if (item.ethereal)
                Positioned(
                  right: 5,
                  top: item.pinned ? 22 : 5,
                  child: Text(
                    'ETH',
                    style: Txt.label.copyWith(fontSize: 8.5, color: t.info),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The Diablo-style item tooltip: centred lines, coloured by meaning, on a near-black glass card.
class ItemTooltip extends StatelessWidget {
  const ItemTooltip({super.key, required this.item, this.rich});
  final Item item;
  final ItemTip? rich;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final name = rich?.name ?? item.name;
    final r = rarityOf(rich?.quality ?? item.quality);
    final lines =
        rich?.lines ??
        [
          ('Item level: ${item.ilvl}', 'plain'),
          ('Sells for ${thousands(item.ilvl * 7)} gold', 'muted'),
        ];
    Color c(String kind) => switch (kind) {
      'magic' => t.rarity(Rarity.magic),
      'muted' => t.textMute,
      _ => t.text,
    };
    return Semantics(
      container: true,
      label: [
        name,
        rich?.base ?? item.kind,
        ...lines.map((l) => l.$1),
      ].join('. '),
      excludeSemantics: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(
          Space.x5,
          Space.x4,
          Space.x5,
          Space.x4,
        ),
        decoration: BoxDecoration(
          color: const Color(0xF2080706),
          borderRadius: BorderRadius.circular(Radii.md),
          border: Border.all(color: t.rarity(r).withValues(alpha: 0.45)),
          boxShadow: const [
            BoxShadow(
              color: Color(0xCC000000),
              blurRadius: 28,
              offset: Offset(0, 12),
            ),
          ],
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              name,
              textAlign: TextAlign.center,
              style: Txt.itemName.copyWith(color: t.rarity(r), fontSize: 17),
            ),
            Text(
              rich?.base ?? item.kind,
              textAlign: TextAlign.center,
              style: Txt.itemName.copyWith(
                color: t.rarity(r),
                fontSize: 14,
                fontVariations: const [FontVariation.weight(400)],
              ),
            ),
            Padding(
              padding: const EdgeInsets.symmetric(vertical: Space.x3),
              child: Row(
                children: [
                  Expanded(
                    child: Container(
                      height: 1,
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          colors: [
                            const Color(0x00000000),
                            t.rarity(r).withValues(alpha: 0.5),
                          ],
                        ),
                      ),
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 6),
                    child: GlyphIcon(
                      Glyph.sparkle,
                      size: 9,
                      color: t.rarity(r).withValues(alpha: 0.8),
                    ),
                  ),
                  Expanded(
                    child: Container(
                      height: 1,
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          colors: [
                            t.rarity(r).withValues(alpha: 0.5),
                            const Color(0x00000000),
                          ],
                        ),
                      ),
                    ),
                  ),
                ],
              ),
            ),
            for (final (i, l) in lines.indexed)
              Padding(
                padding: EdgeInsets.only(
                  top: l.$2 == 'muted' ? Space.x3 : (i == 0 ? 0 : 3),
                ),
                child: Text(
                  l.$1,
                  textAlign: TextAlign.center,
                  style: (l.$2 == 'magic' ? Txt.bodyStrong : Txt.body).copyWith(
                    color: c(l.$2),
                    fontFeatures: const [FontFeature.tabularFigures()],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
