// Tripwire probes (card tripprobe): a copy of the shell whose Settings section holds a plain EditableText field. Not part
// of the product entry points; build it with `-t lib/probe/probe_main.dart`. Measurements only, no decisions.
import 'dart:io';

import 'package:flutter/widgets.dart';

import '../effects/budget.dart';
import '../panels/shell.dart';
import '../theme/tokens.dart';

/// A field with the log hook the probes read: every change of text, selection or composing range is passed to [onEvent].
class ProbeField extends StatefulWidget {
  const ProbeField({super.key, this.onEvent, this.controller});
  final void Function(String)? onEvent;
  final TextEditingController? controller;
  @override
  State<ProbeField> createState() => _ProbeFieldState();
}

class _ProbeFieldState extends State<ProbeField> {
  late final TextEditingController _c =
      widget.controller ?? TextEditingController();
  final _f = FocusNode();
  TextEditingValue? _last;

  @override
  void initState() {
    super.initState();
    _c.addListener(() {
      final v = _c.value;
      if (v == _last) return;
      _last = v;
      widget.onEvent?.call(
        'len=${v.text.length} sel=${v.selection.start}-${v.selection.end} comp=${v.composing.start}-${v.composing.end}',
      );
    });
  }

  @override
  void dispose() {
    if (widget.controller == null) _c.dispose();
    _f.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final style = TextStyle(color: t.color('text'), fontSize: t.type('body'));
    return Container(
      width: 480,
      padding: EdgeInsets.all(t.space('x2')),
      decoration: BoxDecoration(
        border: Border.all(color: t.color('line')),
        borderRadius: BorderRadius.circular(t.radius('md')),
      ),
      child: EditableText(
        key: const ValueKey('probe-field'),
        controller: _c,
        focusNode: _f,
        autofocus: true,
        maxLines: null,
        style: style,
        cursorColor: t.color('gold'),
        backgroundCursorColor: t.color('textDim'),
        selectionColor: t.color('gold').withValues(alpha: 0.35),
      ),
    );
  }
}

class ProbeApp extends StatefulWidget {
  const ProbeApp({
    super.key,
    required this.tokens,
    required this.budget,
    this.onField,
  });
  final Tokens tokens;
  final EffectsBudget budget;
  final void Function(String)? onField;
  @override
  State<ProbeApp> createState() => _ProbeAppState();
}

class _ProbeAppState extends State<ProbeApp> {
  @override
  Widget build(BuildContext context) {
    final t = widget.tokens;
    return TokenScope(
      tokens: t,
      child: WidgetsApp(
        color: t.color('bg'),
        title: 'd.idle probe',
        debugShowCheckedModeBanner: false,
        pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
          settings: settings,
          pageBuilder: (c, _, _) => builder(c),
        ),
        builder: (c, _) => EffectsScope(
          budget: widget.budget,
          child: Shell(
            initial: 'settings',
            content: (c, s) => s == 'settings'
                ? ProbeField(onEvent: widget.onField)
                : SectionStub(
                    title: sections.firstWhere((x) => x.id == s).label,
                  ),
          ),
        ),
      ),
    );
  }
}

String envOr(String k, String d) => Platform.environment[k] ?? d;
