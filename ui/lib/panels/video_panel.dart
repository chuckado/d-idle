// The Video panel of the Live view: the game picture from the bot's MJPEG stream, only while it is wanted (the panel is
// on screen, the window focused, the user recently active; rules in state/video_model.dart). Leaving the Live section
// disposes this widget, which closes the connection. One decoded frame is held; a frame that arrives while the previous
// one is still decoding replaces the waiting one (the rest are dropped). No animation: the picture is the only thing
// that repaints, and only while the stream runs, so the effects budget is untouched.
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import '../effects/budget.dart';
import '../state/video_model.dart';
import '../theme/tokens.dart';

/// Turns JPEG bytes into a picture; tests pass a fake.
typedef FrameDecoder = Future<ui.Image> Function(Uint8List bytes);

class VideoPanel extends StatefulWidget {
  const VideoPanel({
    super.key,
    required this.source,
    this.policy = const VideoPolicy(),
    this.decoder = decodeImageFromList,
    this.sinceInput,
    this.now,
  });
  final FrameSource source;
  final VideoPolicy policy;
  final FrameDecoder decoder;

  /// Time since the last user input; null reads the effects budget of the window (none: never idle).
  final Duration Function()? sinceInput;

  /// Clock of the frame-rate cap; tests pass a fake.
  final DateTime Function()? now;

  @override
  State<VideoPanel> createState() => _VideoPanelState();
}

class _VideoPanelState extends State<VideoPanel> with WidgetsBindingObserver {
  late final VideoModel _m;
  EffectsBudget? _budget;
  ui.Image? _img;
  Uint8List? _pending, _lastSeen;
  bool _decoding = false, _inDeps = false;

  static bool _focusedNow() {
    final s = WidgetsBinding.instance.lifecycleState;
    return s == null || s == AppLifecycleState.resumed;
  }

  @override
  void initState() {
    super.initState();
    _m = VideoModel(
      widget.source,
      policy: widget.policy,
      now: widget.now,
      sinceInput:
          widget.sinceInput ?? () => _budget?.input.sinceInput ?? Duration.zero,
    )..addListener(_onModel);
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final b = EffectsScope.maybeOf(context);
    if (b != _budget) {
      _budget?.removeListener(_onBudget);
      _budget = b?..addListener(_onBudget);
    }
    // Leaving the Live section disposes this widget (that is the usual "hidden"). A tree that keeps it mounted but
    // switches its tickers off (Offstage) counts as hidden too, except under the effects budget, which also turns
    // tickers off for reduce-motion and unfocus; there the budget and the lifecycle decide.
    _inDeps = true;
    _m.update(
      visible: b != null || TickerMode.valuesOf(context).enabled,
      focused: _focusedNow(),
    );
    _inDeps = false;
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState s) =>
      _m.update(focused: s == AppLifecycleState.resumed);

  void _onBudget() => _m.update(focused: _focusedNow());

  void _onModel() {
    final f = _m.frame;
    if (f == null) {
      _img?.dispose();
      _img = null;
      _pending = _lastSeen = null;
    } else if (!identical(f, _lastSeen)) {
      _lastSeen = f;
      _pending = f; // replaces a waiting frame: bounded to one in flight and one waiting
      _decodeNext();
    }
    if (mounted && !_inDeps) setState(() {});
  }

  Future<void> _decodeNext() async {
    if (_decoding) return;
    _decoding = true;
    try {
      while (_pending != null) {
        final bytes = _pending!;
        _pending = null;
        ui.Image? next;
        try {
          next = await widget.decoder(bytes);
        } catch (_) {
          continue; // a bad frame is skipped
        }
        if (!mounted || _m.frame == null) {
          next.dispose();
          continue;
        }
        _img?.dispose();
        _img = next;
        setState(() {});
      }
    } finally {
      _decoding = false;
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _budget?.removeListener(_onBudget);
    _m.removeListener(_onModel);
    _m.dispose();
    _img?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final Widget inner = switch (_m.state) {
      VideoState.live when _img != null => RawImage(
        image: _img,
        fit: BoxFit.contain,
        filterQuality: FilterQuality.low,
      ),
      VideoState.live ||
      VideoState.connecting => _note(t, 'Connecting to the game video...'),
      VideoState.noFeed => _note(t, 'No game video. ${_m.detail}'),
      VideoState.error => Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          _note(t, 'Game video failed. ${_m.detail}'),
          SizedBox(height: t.space('x2')),
          Semantics(
            button: true,
            label: 'Retry the game video',
            child: GestureDetector(
              key: const ValueKey('video-retry'),
              onTap: _m.retry,
              child: Text(
                'Retry',
                style: TextStyle(
                  color: t.color('gold'),
                  fontSize: t.type('body'),
                ),
              ),
            ),
          ),
        ],
      ),
      VideoState.stopped => _note(
        t,
        'Game video paused while the window is inactive.',
      ),
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('Game', style: dim),
        SizedBox(height: t.space('x1')),
        AspectRatio(
          aspectRatio: widget.policy.aspect,
          child: Container(
            key: const ValueKey('video-box'),
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: t.color('inset'),
              borderRadius: BorderRadius.circular(t.radius('lg')),
              border: Border.all(color: t.color('line')),
            ),
            child: inner,
          ),
        ),
      ],
    );
  }

  Widget _note(Tokens t, String msg) => Semantics(
    liveRegion: true,
    label: msg,
    child: ExcludeSemantics(
      child: Text(
        msg,
        textAlign: TextAlign.center,
        style: TextStyle(color: t.color('textDim'), fontSize: t.type('small')),
      ),
    ),
  );
}
