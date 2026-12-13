// Small pieces the read-only sections share: title, dim note, card, label/value line, loading/error switch. Tokens only.
import 'package:flutter/widgets.dart';

import '../state/read_model.dart';
import '../theme/tokens.dart';

class SectionPage extends StatelessWidget {
  const SectionPage({super.key, required this.title, required this.children});
  final String title;
  final List<Widget> children;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return SingleChildScrollView(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 760),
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
