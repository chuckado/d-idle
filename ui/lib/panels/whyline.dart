// The status line under the video: ONE verdict (Going well / Check / Needs you, always spelled in words, never colour
// alone), the held whyline sentence, and a "Why" disclosure with two levels at most: level 1 the last reasons and what is
// refusing the hero now, level 2 the decision ring and notices. Read-only; the data is WhyView (state/why_model.dart).
import 'package:flutter/widgets.dart';

import '../state/health_model.dart';
import '../state/scoped_loader.dart';
import '../state/why_model.dart';
import '../theme/tokens.dart';
import 'section_bits.dart' show PanelButton;

enum Verdict { ok, check, act, unknown }

/// The worst light: bad, warn, ok; unknown only when no light is known.
Light worstOf(Iterable<Light> ls) {
  for (final w in const [Light.bad, Light.warn, Light.ok]) {
    if (ls.contains(w)) return w;
  }
  return Light.unknown;
}

/// [needs] is the count of things waiting for the player, [worst] the worst health light.
Verdict verdictOf(int needs, Light worst) => needs > 0 || worst == Light.bad
    ? Verdict.act
    : worst == Light.warn
    ? Verdict.check
    : worst == Light.unknown
    ? Verdict.unknown
    : Verdict.ok;

/// The 1.6 server verdict word; null for an empty or unknown-to-us value (the caller derives it instead).
Verdict? serverVerdictOf(String s) => switch (s) {
  'going_well' => Verdict.ok,
  'check' => Verdict.check,
  'needs_you' => Verdict.act,
  'unknown' => Verdict.unknown,
  _ => null,
};

String verdictWord(Verdict v) => switch (v) {
  Verdict.ok => 'Going well',
  Verdict.check => 'Check',
  Verdict.act => 'Needs you',
  Verdict.unknown => 'Status unknown',
};

/// A tap target that opens [body]; used for the Why levels and the digest timeline.
class Disclosure extends StatefulWidget {
  const Disclosure({
    super.key,
    required this.label,
    required this.child,
    this.initiallyOpen = false,
  });
  final String label;
  final Widget child;
  final bool initiallyOpen;
  @override
  State<Disclosure> createState() => _DisclosureState();
}

class _DisclosureState extends State<Disclosure> {
  late bool _open = widget.initiallyOpen;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: EdgeInsets.symmetric(vertical: t.space('x1')),
          child: Align(
            alignment: Alignment.centerLeft,
            child: PanelButton(
              '${_open ? '[-]' : '[+]'} ${widget.label}',
              () => setState(() => _open = !_open),
              semanticLabel: '${widget.label}, ${_open ? 'open' : 'closed'}',
            ),
          ),
        ),
        if (_open) widget.child,
      ],
    );
  }
}

class WhyPanel extends StatelessWidget {
  const WhyPanel({
    super.key,
    required this.model,
    this.needs = 0,
    this.worst = Light.unknown,
  });
  final ScopedLoader<WhyView> model;
  final int needs;
  final Light worst;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) => _body(c, TokenScope.of(c)),
  );

  Widget _body(BuildContext c, Tokens t) {
    final v = model.value;
    final verdict =
        serverVerdictOf(v?.serverVerdict ?? '') ?? verdictOf(needs, worst);
    final vcol = switch (verdict) {
      Verdict.ok => t.color('good'),
      Verdict.check => t.color('warn'),
      Verdict.act => t.color('bad'),
      Verdict.unknown => t.color('textMute'),
    };
    final small = TextStyle(
      color: t.color('textDim'),
      fontSize: t.type('small'),
    );
    final text = v == null
        ? (model.error.isEmpty
              ? 'Reading what the hero is doing...'
              : 'The reason line is unavailable.')
        : v.text.isEmpty
        ? 'No reason reported yet.'
        : v.text;
    return Semantics(
      container: true,
      label: 'Status: ${verdictWord(verdict)}. $text',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ExcludeSemantics(
            child: Text.rich(
              TextSpan(
                children: [
                  TextSpan(
                    text: verdictWord(verdict),
                    style: TextStyle(color: vcol, fontWeight: FontWeight.w700),
                  ),
                  TextSpan(
                    text: needs > 0 ? ' ($needs waiting)' : '',
                    style: small,
                  ),
                  TextSpan(
                    text: '  $text',
                    style: TextStyle(color: t.color('text')),
                  ),
                ],
              ),
              style: TextStyle(fontSize: t.type('body')),
            ),
          ),
          if (v != null && v.verdictReason.isNotEmpty)
            Text(v.verdictReason, style: small),
          if (v != null &&
              (v.history.length > 1 || v.refusals.isNotEmpty || v.hasExplain))
            Disclosure(label: 'Why', child: _level1(t, v, small)),
        ],
      ),
    );
  }

  /// Level 1: the last reasons and what refuses the hero now. Level 2 (inside): the decision ring and notices.
  Widget _level1(Tokens t, WhyView v, TextStyle small) {
    final body = TextStyle(color: t.color('text'), fontSize: t.type('small'));
    return Padding(
      padding: EdgeInsets.only(left: t.space('x3')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final h in v.history.reversed.skip(1).take(4))
            Text('Before: ${h.text}', style: small),
          if (v.refusals.isEmpty && v.hasExplain)
            Text('Nothing is refusing the hero now.', style: small),
          for (final r in v.refusals.take(4))
            Text(
              'Waiting: ${r.what}. Needs ${r.need}${r.wake.isEmpty ? '' : ', ends when ${r.wake}'}.',
              style: body,
            ),
          if (v.journey.isNotEmpty) Text('Journey: ${v.journey}', style: body),
          if (v.difficulty.isNotEmpty)
            Text('Next difficulty: ${v.difficulty}', style: body),
          if (v.decisions.isNotEmpty || v.notices.isNotEmpty)
            Disclosure(
              label: 'Details',
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (final n in v.notices) Text('Notice: $n', style: body),
                  for (final d in v.decisions.reversed.take(8))
                    Text(
                      '${d.code}${d.area.isEmpty ? '' : ' in ${d.area}'}${d.family.isEmpty ? '' : ' (${d.family})'}',
                      style: small,
                    ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
