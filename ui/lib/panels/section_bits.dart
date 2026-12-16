// Small pieces the read-only sections share: title, dim note, card, label/value line, loading/error switch. Tokens only.
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../state/read_model.dart';
import '../theme/tokens.dart';

class SectionPage extends StatelessWidget {
  const SectionPage({
    super.key,
    required this.title,
    required this.children,
    this.maxWidth = 760,
  });
  final String title;
  final List<Widget> children;
  final double maxWidth;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return SingleChildScrollView(
      child: ConstrainedBox(
        constraints: BoxConstraints(maxWidth: maxWidth),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              style: TextStyle(
                color: t.color('text'),
                fontSize: t.type('title'),
                fontWeight: FontWeight.w600,
              ),
            ),
            ...children,
          ],
        ),
      ),
    );
  }
}

class Heading extends StatelessWidget {
  const Heading(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x4'), bottom: t.space('x2')),
      child: Text(
        text,
        style: TextStyle(
          color: t.color('textDim'),
          fontSize: t.type('body'),
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}

class Note extends StatelessWidget {
  const Note(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x2')),
      child: Text(
        text,
        style: TextStyle(color: t.color('textDim'), fontSize: t.type('body')),
      ),
    );
  }
}

/// A panel-coloured box; [label] is read out as one phrase.
class CardBox extends StatelessWidget {
  const CardBox({super.key, required this.label, required this.children});
  final String label;
  final List<Widget> children;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Semantics(
      container: true,
      label: label,
      child: Container(
        width: double.infinity,
        margin: EdgeInsets.only(bottom: t.space('x2')),
        padding: EdgeInsets.all(t.space('x3')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('md')),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: children,
        ),
      ),
    );
  }
}

class Line extends StatelessWidget {
  const Line(this.text, {super.key, this.dim = false, this.small = false});
  final String text;
  final bool dim, small;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Text(
      text,
      style: TextStyle(
        color: t.color(dim ? 'textDim' : 'text'),
        fontSize: t.type(small ? 'small' : 'body'),
      ),
    );
  }
}

/// Label and value pairs in two columns, the way the game's character screen lists them: the label dim, the value plain.
class StatGrid extends StatelessWidget {
  const StatGrid(this.cells, {super.key});
  final List<(String, String)> cells;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    Widget cell((String, String) c) => Expanded(
      child: Row(
        children: [
          Expanded(
            child: Text(
              c.$1,
              style: TextStyle(
                color: t.color('textDim'),
                fontSize: t.type('small'),
              ),
            ),
          ),
          Padding(
            padding: EdgeInsets.only(right: t.space('x3')),
            child: Text(
              c.$2,
              style: TextStyle(
                color: t.color('text'),
                fontSize: t.type('body'),
              ),
            ),
          ),
        ],
      ),
    );
    return Column(
      children: [
        for (var i = 0; i < cells.length; i += 2)
          Row(
            children: [
              cell(cells[i]),
              if (i + 1 < cells.length) cell(cells[i + 1]) else const Spacer(),
            ],
          ),
      ],
    );
  }
}

/// The loading / error note of a model that has no data yet, else [build] of the data. [what] names the section ("Loadout").
class ModelBody<T> extends StatelessWidget {
  const ModelBody({
    super.key,
    required this.model,
    required this.what,
    required this.builder,
  });
  final ReadModel<T> model;
  final String what;
  final Widget Function(T) builder;
  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) {
      final v = model.view;
      if (v != null) return builder(v);
      return Note(
        model.state == ReadState.error
            ? '$what unavailable'
            : 'Loading ${what.toLowerCase()}...',
      );
    },
  );
}

/// The one action button: reachable with Tab, Enter or Space activates it, a 2 px gold ring shows the focus, and it reads
/// out as an enabled or disabled button named [label]. [onTap] null disables it. [large] is the roomier retry size.
class PanelButton extends StatefulWidget {
  const PanelButton(
    this.label,
    this.onTap, {
    super.key,
    this.danger = false,
    this.large = false,
    this.semanticLabel,
  });
  final String label;
  final VoidCallback? onTap;
  final bool danger, large;

  /// What a screen reader says when it is longer than the visible word ("Retry the game video").
  final String? semanticLabel;
  @override
  State<PanelButton> createState() => _PanelButtonState();
}

class _PanelButtonState extends State<PanelButton> {
  bool _focus = false;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final on = widget.onTap != null;
    final col = t.color(!on ? 'textMute' : (widget.danger ? 'bad' : 'gold'));
    return Semantics(
      button: true,
      enabled: on,
      label: widget.semanticLabel ?? widget.label,
      onTap: widget.onTap,
      excludeSemantics: true,
      child: FocusableActionDetector(
        enabled: on,
        onShowFocusHighlight: (v) => setState(() => _focus = v),
        shortcuts: const {
          SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
          SingleActivator(LogicalKeyboardKey.space): ActivateIntent(),
        },
        actions: {
          ActivateIntent: CallbackAction<ActivateIntent>(
            onInvoke: (_) {
              widget.onTap?.call();
              return null;
            },
          ),
        },
        mouseCursor: on ? SystemMouseCursors.click : MouseCursor.defer,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: widget.onTap,
          child: Container(
            padding: EdgeInsets.symmetric(
              horizontal: t.space(widget.large ? 'x4' : 'x3'),
              vertical: t.space(widget.large ? 'x2' : 'x1'),
            ),
            decoration: BoxDecoration(
              // the ring is always the same 2 px outline, never colour alone
              border: Border.all(
                color: _focus ? t.color('gold') : col,
                width: _focus ? 2 : 1,
              ),
              borderRadius: BorderRadius.circular(
                t.radius(widget.large ? 'md' : 'sm'),
              ),
            ),
            child: Text(
              widget.label,
              style: TextStyle(
                color: col,
                fontSize: t.type(widget.large ? 'body' : 'small'),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
