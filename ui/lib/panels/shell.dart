// Window shell: sidebar navigation (Live, Vault, Quests, Alerts, Journal, Hero, Characters, Orders, Settings) and the content area. The sidebar collapses to an icon
// rail under [collapseBelow] wide windows or on Ctrl/Cmd+B; Up/Down move the selection, Tab moves focus, Enter selects.
// Placeholder glyphs only (no game art).
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../effects/budget.dart';
import '../layout/window_class.dart';
import '../theme/tokens.dart';

class Section {
  const Section(this.id, this.label, this.glyph);
  final String id, label, glyph;
}

const sections = [
  Section('live', 'Live', 'L'),
  Section('vault', 'Vault', 'V'),
  Section('quests', 'Quests', 'Q'),
  Section('alerts', 'Alerts', 'A'),
  Section('journal', 'Journal', 'J'),
  Section('hero', 'Hero', 'H'),
  Section('builds', 'Builds', 'B'),
  Section('characters', 'Characters', 'C'),
  Section('orders', 'Orders', 'O'),
  Section('settings', 'Settings', 'S'),
];

/// Rail below this width (the Expanded class starts here, research note section 7); compact hides the sidebar behind a menu button.
const collapseBelow = WindowClass.expandedFrom;
const sidebarWide = 200.0, sidebarRail = 56.0;

/// The section to open at start-up (`DIDLE_INITIAL_SECTION`: runtime env or
/// `--dart-define`). Null, empty or unknown gives the default section; an unknown name is reported through [log].
String parseInitialSection(String? name, {void Function(String)? log}) {
  final n = (name ?? '').trim().toLowerCase();
  if (n.isEmpty) return sections.first.id;
  if (sections.any((s) => s.id == n)) return n;
  log?.call(
    'DIDLE_INITIAL_SECTION="$name" is not a section (${sections.map((s) => s.id).join(', ')}); opening ${sections.first.id}',
  );
  return sections.first.id;
}

class Shell extends StatefulWidget {
  const Shell({
    super.key,
    required this.content,
    this.initial = 'live',
    this.forceCollapsed,
    this.banner,
  });
  final Widget Function(BuildContext, String section) content;
  final String initial;

  /// Shown above the content of every section (the link state); null or an empty box when all is well.
  final Widget? banner;

  /// Tests and the screenshot harness pin the sidebar; null means by width, toggled by the user.
  final bool? forceCollapsed;

  @override
  State<Shell> createState() => _ShellState();
}

class _ShellState extends State<Shell> {
  late String _sel = widget.initial;
  bool? _user; // the user's toggle; null follows the width
  bool _menuOpen = false; // compact: the sidebar overlay
  final _nodes = [for (final _ in sections) FocusNode()];

  @override
  void dispose() {
    for (final n in _nodes) {
      n.dispose();
    }
    super.dispose();
  }

  void _select(int i) {
    setState(() {
      _sel = sections[i].id;
      _menuOpen = false;
    });
    _nodes[i].requestFocus();
  }

  void _move(int d) {
    final i = sections.indexWhere((s) => s.id == _sel);
    _select((i + d) % sections.length);
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return LayoutBuilder(builder: (c0, box) => _build(c0, box.maxWidth, t));
  }

  Widget _build(BuildContext context, double width, Tokens t) {
    final cls = WindowClass.of(width);
    final compact = cls == WindowClass.compact;
    final collapsed =
        widget.forceCollapsed ?? _user ?? cls == WindowClass.medium;
    void toggle() => setState(() {
      if (compact) {
        _menuOpen = !_menuOpen;
      } else {
        _user = !collapsed;
      }
    });
    Widget sidebar(bool narrow, double width) => AnimatedContainer(
      duration: EffectsScope.of(context).policy
          .transition(EffectsScope.of(context).input, t.motion('base')),
      width: width,
      color: t.color('panel'),
      child: FocusTraversalGroup(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SizedBox(height: t.space('x4')),
            for (var i = 0; i < sections.length; i++)
              _Item(
                section: sections[i],
                node: _nodes[i],
                selected: sections[i].id == _sel,
                collapsed: narrow,
                onTap: () => _select(i),
                t: t,
              ),
          ],
        ),
      ),
    );
    final cap = contentCap(cls, contentKindOf(_sel));
    final body = ColoredBox(
      color: t.color('bg'),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (compact)
            Align(
              alignment: Alignment.centerLeft,
              child: Semantics(
                button: true,
                label: 'Menu',
                excludeSemantics: true,
                onTap: toggle,
                child: GestureDetector(
                  key: const ValueKey('menu-button'),
                  behavior: HitTestBehavior.opaque,
                  onTap: toggle,
                  child: SizedBox(
                    width: 48,
                    height: 40,
                    child: Center(
                      child: Text(
                        '=',
                        style: TextStyle(
                          color: t.color('textDim'),
                          fontSize: t.type('title'),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ?widget.banner,
          Expanded(
            child: Align(
              alignment: Alignment.topCenter,
              child: ConstrainedBox(
                key: const ValueKey('content-cap'),
                constraints: BoxConstraints(maxWidth: cap ?? double.infinity),
                child: SizedBox(
                  width: double.infinity,
                  child: Padding(
                    padding: EdgeInsets.all(cls.margin),
                    child: Align(
                      alignment: Alignment.topLeft,
                      child: Builder(builder: (c) => widget.content(c, _sel)),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
    return WindowClassScope(
      value: cls,
      child: CallbackShortcuts(
        bindings: {
          const SingleActivator(LogicalKeyboardKey.keyB, control: true): toggle,
          const SingleActivator(LogicalKeyboardKey.keyB, meta: true): toggle,
          const SingleActivator(LogicalKeyboardKey.arrowDown): () => _move(1),
          const SingleActivator(LogicalKeyboardKey.arrowUp): () => _move(-1),
        },
        child: FocusScope(
          autofocus: true,
          child: compact
              ? Stack(
                  children: [
                    body,
                    if (_menuOpen) ...[
                      Positioned.fill(
                        child: GestureDetector(
                          key: const ValueKey('menu-scrim'),
                          onTap: () => setState(() => _menuOpen = false),
                          child: const ColoredBox(color: Color(0x88000000)),
                        ),
                      ),
                      Positioned(
                        left: 0,
                        top: 0,
                        bottom: 0,
                        child: sidebar(false, sidebarWide),
                      ),
                    ],
                  ],
                )
              : Row(
                  children: [
                    sidebar(collapsed, collapsed ? sidebarRail : sidebarWide),
                    Container(width: 1, color: t.color('line')),
                    Expanded(child: body),
                  ],
                ),
        ),
      ),
    );
  }
}

class _Item extends StatefulWidget {
  const _Item({
    required this.section,
    required this.node,
    required this.selected,
    required this.collapsed,
    required this.onTap,
    required this.t,
  });
  final Section section;
  final FocusNode node;
  final bool selected, collapsed;
  final VoidCallback onTap;
  final Tokens t;
  @override
  State<_Item> createState() => _ItemState();
}

class _ItemState extends State<_Item> {
  bool _focus = false;

  @override
  Widget build(BuildContext context) {
    final t = widget.t;
    final s = widget.section;
    final color = widget.selected ? t.color('gold') : t.color('textDim');
    return Semantics(
      button: true,
      selected: widget.selected,
      label: s.label,
      excludeSemantics: true,
      onTap: widget.onTap,
      child: FocusableActionDetector(
        focusNode: widget.node,
        onShowFocusHighlight: (v) => setState(() => _focus = v),
        actions: {
          ActivateIntent: CallbackAction<ActivateIntent>(
            onInvoke: (_) {
              widget.onTap();
              return null;
            },
          ),
        },
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: widget.onTap,
          child: Container(
            height: 40,
            margin: EdgeInsets.symmetric(
              horizontal: t.space('x2'),
              vertical: 2,
            ),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(t.radius('md')),
              // The focus ring is always the same 2 px gold outline, never colour alone.
              border: Border.all(
                color: _focus ? t.color('gold') : const Color(0x00000000),
                width: 2,
              ),
            ),
            child: Stack(
              children: [
                // Selected: the breathing glow stays (effects budget) but at a third of its old strength, under a crisp edge:
                // a 1 px outline and a 2 px bar in the accent colour. The edge is static, so the row reads sharp.
                if (widget.selected) ...[
                  Positioned.fill(
                    child: Glow(
                      color: t.color('gold').withValues(alpha: 0.35),
                      radius: t.radius('md'),
                      label: '${s.label} selected',
                    ),
                  ),
                  Positioned.fill(
                    child: DecoratedBox(
                      key: const ValueKey('nav-selected'),
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(t.radius('md')),
                        border: Border.all(
                          color: t.color('gold').withValues(alpha: 0.5),
                        ),
                      ),
                    ),
                  ),
                  Positioned(
                    left: 0,
                    top: 8,
                    bottom: 8,
                    width: 2,
                    child: ColoredBox(color: t.color('gold')),
                  ),
                ],
                Row(
                  children: [
                    SizedBox(
                      width: sidebarRail - t.space('x2') * 2 - 4,
                      child: Center(
                        child: Text(
                          s.glyph,
                          style: TextStyle(
                            color: color,
                            fontSize: t.type('title'),
                          ),
                        ),
                      ),
                    ),
                    if (!widget.collapsed)
                      Expanded(
                        child: Text(
                          s.label,
                          maxLines: 1,
                          overflow: TextOverflow.clip,
                          style: TextStyle(
                            color: color,
                            fontSize: t.type('body'),
                          ),
                        ),
                      ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class SectionStub extends StatelessWidget {
  const SectionStub({super.key, required this.title});
  final String title;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Text(
      '$title: coming soon',
      style: TextStyle(color: t.color('textDim'), fontSize: t.type('title')),
    );
  }
}
