// Reusable building blocks: Panel, Button, Chip, Meter, Stat. All read DTokens; no colours inline.
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../data/fixture.dart';
import '../theme/tokens.dart';
import 'icons.dart';

/// A raised card: vertical gradient, hairline border with a warm top highlight, soft drop shadow.
class Panel extends StatelessWidget {
  const Panel({
    super.key,
    this.title,
    this.trailing,
    required this.child,
    this.padding = const EdgeInsets.all(Space.x5),
    this.flexChild = false,
  });
  final String? title;
  final Widget? trailing;
  final Widget child;
  final EdgeInsets padding;

  /// The body takes only the height that is left (it should then scroll or clip itself).
  final bool flexChild;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: t.panelGradient,
        borderRadius: BorderRadius.circular(Radii.lg),
        border: Border.all(color: t.line),
        boxShadow: t.panelShadow,
      ),
      child: DecoratedBox(
        // the warm hairline along the top edge that makes the card read as lit from above
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(Radii.lg),
          gradient: LinearGradient(
            begin: Alignment.topCenter,
            end: const Alignment(0, -0.92),
            colors: [
              t.goldBright.withValues(alpha: 0.07),
              t.goldBright.withValues(alpha: 0),
            ],
          ),
        ),
        child: Padding(
          padding: padding,
          child: title == null
              ? child
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Row(
                      children: [
                        Semantics(
                          header: true,
                          child: Text(
                            title!.toUpperCase(),
                            style: Txt.panelTitle.copyWith(color: t.goldBright),
                          ),
                        ),
                        const SizedBox(width: Space.x3),
                        Expanded(child: Container(height: 1, color: t.line)),
                        if (trailing != null) ...[
                          const SizedBox(width: Space.x3),
                          trailing!,
                        ],
                      ],
                    ),
                    const SizedBox(height: Space.x3),
                    flexChild ? Flexible(child: child) : child,
                  ],
                ),
        ),
      ),
    );
  }
}

enum ButtonKind { primary, secondary, ghost }

/// A button with hover, pressed and keyboard-focus states (focus ring), animated.
class DButton extends StatefulWidget {
  const DButton(
    this.label, {
    super.key,
    this.icon,
    this.kind = ButtonKind.secondary,
    this.onPressed,
    this.dense = false,
    this.expand = false,
    this.autofocus = false,
  });
  final String label;
  final Glyph? icon;
  final ButtonKind kind;
  final VoidCallback? onPressed;
  final bool dense, expand, autofocus;

  @override
  State<DButton> createState() => _DButtonState();
}

class _DButtonState extends State<DButton> {
  bool _hover = false, _focus = false, _down = false;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final enabled = widget.onPressed != null;
    final (Color bg, Color fg, Color border) = switch (widget.kind) {
      ButtonKind.primary => (
        _hover ? t.goldBright : t.gold,
        t.onGold,
        _hover ? t.goldBright : t.gold,
      ),
      ButtonKind.secondary => (
        _hover ? const Color(0xFF2A241E) : const Color(0xFF211C17),
        t.text,
        _hover ? t.gold.withValues(alpha: 0.7) : t.lineStrong,
      ),
      ButtonKind.ghost => (
        _hover ? const Color(0xFF221D18) : const Color(0x00000000),
        t.textDim,
        _hover ? t.lineStrong : const Color(0x00000000),
      ),
    };
    final h = widget.dense ? 32.0 : 40.0;
    return FocusableActionDetector(
      enabled: enabled,
      autofocus: widget.autofocus,
      mouseCursor: enabled
          ? SystemMouseCursors.click
          : SystemMouseCursors.basic,
      onShowHoverHighlight: (v) => setState(() => _hover = v),
      onShowFocusHighlight: (v) => setState(() => _focus = v),
      actions: {
        ActivateIntent: CallbackAction<ActivateIntent>(
          onInvoke: (_) => widget.onPressed?.call(),
        ),
      },
      shortcuts: const {
        SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
        SingleActivator(LogicalKeyboardKey.space): ActivateIntent(),
      },
      child: Semantics(
        button: true,
        enabled: enabled,
        label: widget.label,
        excludeSemantics: true,
        child: GestureDetector(
          onTapDown: (_) => setState(() => _down = true),
          onTapUp: (_) => setState(() => _down = false),
          onTapCancel: () => setState(() => _down = false),
          onTap: widget.onPressed,
          child: AnimatedScale(
            scale: _down ? 0.97 : 1,
            duration: const Duration(milliseconds: 90),
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 140),
              curve: Curves.easeOut,
              height: h,
              padding: EdgeInsets.symmetric(
                horizontal: widget.dense ? Space.x3 : Space.x4,
              ),
              decoration: BoxDecoration(
                color: widget.kind == ButtonKind.primary ? null : bg,
                gradient: widget.kind == ButtonKind.primary
                    ? LinearGradient(
                        begin: Alignment.topCenter,
                        end: Alignment.bottomCenter,
                        colors: [Color.lerp(bg, Colors.white, 0.12)!, bg],
                      )
                    : null,
                borderRadius: BorderRadius.circular(Radii.md),
                border: Border.all(color: border),
                boxShadow: [
                  if (widget.kind == ButtonKind.primary)
                    BoxShadow(
                      color: t.gold.withValues(alpha: _hover ? 0.38 : 0.22),
                      blurRadius: _hover ? 18 : 12,
                      offset: const Offset(0, 3),
                    ),
                  if (_focus) BoxShadow(color: t.focus, spreadRadius: 2),
                  if (_focus) BoxShadow(color: t.bg, spreadRadius: 1),
                ],
              ),
              child: Row(
                mainAxisSize: widget.expand
                    ? MainAxisSize.max
                    : MainAxisSize.min,
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  if (widget.icon != null) ...[
                    GlyphIcon(
                      widget.icon!,
                      size: widget.dense ? 14 : 16,
                      color: fg,
                    ),
                    const SizedBox(width: Space.x2),
                  ],
                  Text(
                    widget.label,
                    style: Txt.button.copyWith(
                      color: enabled ? fg : t.textMute,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// A small status chip for quest states.
class StateChip extends StatelessWidget {
  const StateChip(this.state, {super.key});
  final QuestState state;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final (String label, Color c, Glyph g) = switch (state) {
      QuestState.ready => ('READY', t.goldBright, Glyph.star),
      QuestState.running => ('RUNNING', t.info, Glyph.play),
      QuestState.held => ('HELD', t.warn, Glyph.hourglass),
      QuestState.done => ('DONE', t.good, Glyph.check),
    };
    return Semantics(
      label: 'state $label',
      excludeSemantics: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(Space.x2, 3, Space.x3, 3),
        decoration: BoxDecoration(
          color: c.withValues(alpha: 0.12),
          borderRadius: BorderRadius.circular(Radii.pill),
          border: Border.all(color: c.withValues(alpha: 0.45)),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            GlyphIcon(g, size: 11, color: c),
            const SizedBox(width: 5),
            Text(label, style: Txt.label.copyWith(color: c)),
          ],
        ),
      ),
    );
  }
}

/// A horizontal meter: inset track, gradient fill with a glossy top, optional label and figures.
class Meter extends StatelessWidget {
  const Meter({
    super.key,
    required this.frac,
    required this.from,
    required this.to,
    this.height = 10,
    this.label,
  });
  final double frac;
  final Color from, to;
  final double height;
  final String? label;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Semantics(
      label: label,
      value: '${(frac * 100).round()} percent',
      child: Container(
        height: height,
        decoration: BoxDecoration(
          color: t.inset,
          borderRadius: BorderRadius.circular(height / 2),
          border: Border.all(
            color: const Color(0xFF000000).withValues(alpha: 0.6),
          ),
        ),
        child: FractionallySizedBox(
          alignment: Alignment.centerLeft,
          widthFactor: frac.clamp(0, 1),
          child: Container(
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(height / 2),
              gradient: LinearGradient(colors: [from, to]),
              boxShadow: [
                BoxShadow(color: to.withValues(alpha: 0.35), blurRadius: 8),
              ],
            ),
            foregroundDecoration: BoxDecoration(
              borderRadius: BorderRadius.circular(height / 2),
              gradient: LinearGradient(
                begin: Alignment.topCenter,
                end: Alignment.bottomCenter,
                colors: [const Color(0x40FFFFFF), const Color(0x00FFFFFF)],
                stops: const [0, 0.55],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// A figure with a caption and an icon: kills, gold, area.
class Stat extends StatelessWidget {
  const Stat({
    super.key,
    required this.glyph,
    required this.value,
    required this.caption,
    this.tint,
  });
  final Glyph glyph;
  final String value, caption;
  final Color? tint;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return MergeSemantics(
      child: Container(
        padding: const EdgeInsets.symmetric(
          horizontal: Space.x3,
          vertical: Space.x3,
        ),
        decoration: BoxDecoration(
          color: t.inset.withValues(alpha: 0.7),
          borderRadius: BorderRadius.circular(Radii.md),
          border: Border.all(color: t.line),
        ),
        child: Row(
          children: [
            Container(
              width: 34,
              height: 34,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: (tint ?? t.gold).withValues(alpha: 0.1),
                border: Border.all(
                  color: (tint ?? t.gold).withValues(alpha: 0.35),
                ),
              ),
              alignment: Alignment.center,
              child: GlyphIcon(
                glyph,
                size: 17,
                color: tint ?? t.goldBright,
                fill: true,
              ),
            ),
            const SizedBox(width: Space.x3),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    value,
                    style: Txt.num.copyWith(color: t.text, fontSize: 16),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 2),
                  Text(
                    caption.toUpperCase(),
                    style: Txt.label.copyWith(color: t.textMute, fontSize: 10),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

String thousands(int n) {
  final s = n.toString();
  final b = StringBuffer();
  for (var i = 0; i < s.length; i++) {
    if (i > 0 && (s.length - i) % 3 == 0) b.write(',');
    b.write(s[i]);
  }
  return b.toString();
}
