// The Video panel of the Live view: the game picture from the bot's MJPEG stream, only while it is wanted (the panel is
// on screen, the window shown, focus does not matter; rules in state/video_model.dart). Leaving the Live section
// disposes this widget, which closes the connection. One decoded frame is held; a frame that arrives while the previous
// one is still decoding replaces the waiting one (the rest are dropped). No animation: the picture is the only thing
// that repaints, and only while the stream runs, so the effects budget is untouched.
import 'dart:ui' as ui;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../effects/budget.dart';
import '../live_view/overlay.dart';
import '../state/video_model.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

/// Turns JPEG bytes into a picture; tests pass a fake. The default (null) decodes at the size the picture is shown at.
typedef FrameDecoder = Future<ui.Image> Function(Uint8List bytes);

/// Decodes a JPEG, at [targetWidth] pixels wide when given. The engine then asks libjpeg for a DCT-scaled decode (1/8 to
/// 8/8 of the size), which skips most of the inverse DCT and colour conversion instead of decoding in full and scaling on
/// the GPU. V on the lab Mac, release build, 800x600 source at 25 fps: 45 % of a core in full, 35 % at 600 wide, 29 % at
/// 400 wide (docs/research/video-cpu-2026-12-13.md). Never pass a width above the source: the engine would upscale.
Future<ui.Image> decodeFrame(Uint8List bytes, {int? targetWidth}) async {
  final codec = await ui.instantiateImageCodec(bytes, targetWidth: targetWidth);
  try {
    return (await codec.getNextFrame()).image;
  } finally {
    codec.dispose();
  }
}

/// The width in device pixels to decode at, or null for a full decode: only when the picture is shown smaller than the
/// source (a 1x display, a small window); a high-DPI display shows it at or above the source size and gets a full decode.
@visibleForTesting
int? decodeWidthFor({
  required double shownLogicalWidth,
  required double devicePixelRatio,
  required int? sourceWidth,
}) {
  if (sourceWidth == null || shownLogicalWidth <= 0) return null;
  final need = (shownLogicalWidth * devicePixelRatio).ceil();
  return need < sourceWidth ? need : null;
}

class VideoPanel extends StatefulWidget {
  const VideoPanel({
    super.key,
    required this.source,
    this.policy = const VideoPolicy(),
    this.decoder,
    this.sinceInput,
    this.now,
  });
  final FrameSource source;
  final VideoPolicy policy;
  final FrameDecoder? decoder;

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
  // The decoded frame lives in a notifier so a new frame repaints only the picture (a RepaintBoundary around one RawImage);
  // the panel itself rebuilds only when its state words change (_sig), not 25 times a second.
  final _imgN = ValueNotifier<ui.Image?>(null);
  ui.Image? get _img => _imgN.value;
  Object? _sig;
  int? _sourceW; // width of the last full decode: the size of the stream
  double _shownW = 0,
      _dpr = 1; // logical width the picture is drawn at, set by layout
  Uint8List? _pending, _lastSeen;
  bool _decoding = false, _inDeps = false;
  bool _fill = false, _info = true, _full = false;
  final _tick = ValueNotifier<int>(
    0,
  ); // bumps on every repaint cause; the fullscreen route listens

  /// Resumed and inactive (unfocused but visible) play; hidden, paused and detached (minimized or hidden) do not.
  static bool _shownIn(AppLifecycleState? s) =>
      s == null ||
      s == AppLifecycleState.resumed ||
      s == AppLifecycleState.inactive;

  static bool _shownNow() => _shownIn(WidgetsBinding.instance.lifecycleState);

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
      visible: _full || b != null || TickerMode.valuesOf(context).enabled,
      shown: _shownNow(),
    );
    _inDeps = false;
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState s) =>
      _m.update(shown: _shownIn(s));

  void _onBudget() => _m.update(shown: _shownNow());

  void _onModel() {
    final f = _m.frame;
    if (f == null) {
      final old = _img;
      _imgN.value = null;
      old?.dispose();
      _pending = _lastSeen = null;
    } else if (!identical(f, _lastSeen)) {
      _lastSeen = f;
      _pending = f; // replaces a waiting frame: bounded to one in flight and one waiting
      _decodeNext();
    }
    final sig = Object.hash(
      _m.state,
      _m.detail,
      _m.stalled,
      _m.reconnecting,
      f == null,
    );
    if (sig == _sig) return; // a new frame alone changes nothing the panel draws except the picture
    _sig = sig;
    if (mounted && !_inDeps) setState(() {});
    _tick.value++;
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
          final d = widget.decoder;
          final tw = decodeWidthFor(
            shownLogicalWidth: _shownW,
            devicePixelRatio: _dpr,
            sourceWidth: _sourceW,
          );
          next = d != null
              ? await d(bytes)
              : await decodeFrame(bytes, targetWidth: tw);
          if (d == null && tw == null) _sourceW = next.width;
        } catch (_) {
          continue; // a bad frame is skipped
        }
        if (!mounted || _m.frame == null) {
          next.dispose();
          continue;
        }
        final old = _img;
        _imgN.value = next;
        if (old == null) {
          setState(() {}); // the first picture shows the buttons
          _tick.value++;
        } else {
          // the RawImage still holds it until the frame that paints the new one
          WidgetsBinding.instance.addPostFrameCallback((_) => old.dispose());
        }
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
    _imgN.dispose();
    _tick.dispose();
    super.dispose();
  }

  void _openFull() {
    setState(() => _full = true);
    Navigator.of(context)
        .push<void>(
          PageRouteBuilder<void>(
            opaque: true,
            pageBuilder: (c, _, _) => _FullView(
              tick: _tick,
              picture: _picture,
              onClose: () => Navigator.of(c).pop(),
            ),
          ),
        )
        .whenComplete(() {
          if (!mounted) return;
          setState(() => _full = false);
          _m.update(visible: true);
        });
  }

  /// The picture and its states, shared by the inline box and the fullscreen route.
  Widget _picture(BuildContext context, {required bool big}) {
    final t = TokenScope.of(context);
    final keep =
        _img != null && (_m.reconnecting || _m.state == VideoState.live);
    final Widget inner = switch (_m.state) {
      _ when keep => Stack(
        fit: StackFit.expand,
        children: [
          RepaintBoundary(
            child: LayoutBuilder(
              builder: (c, box) {
                // the width the picture is drawn at (contain keeps the stream's aspect), for the next decode
                final a = widget.policy.aspect;
                _shownW = _fill
                    ? (box.maxWidth > box.maxHeight * a
                          ? box.maxWidth
                          : box.maxHeight * a)
                    : (box.maxWidth < box.maxHeight * a
                          ? box.maxWidth
                          : box.maxHeight * a);
                _dpr = MediaQuery.maybeDevicePixelRatioOf(c) ?? 1;
                return ValueListenableBuilder<ui.Image?>(
                  valueListenable: _imgN,
                  builder: (_, img, _) => RawImage(
                    image: img,
                    fit: _fill ? BoxFit.cover : BoxFit.contain,
                    filterQuality: FilterQuality.low,
                  ),
                );
              },
            ),
          ),
          if (_m.reconnecting || _m.stalled)
            Align(
              alignment: Alignment.topCenter,
              child: _chip(
                t,
                _m.stalled
                    ? 'No new frames. Reconnecting...'
                    : 'Reconnecting...',
              ),
            ),
          if (_info) _overlay(context, t),
        ],
      ),
      VideoState.live ||
      VideoState.connecting => _note(t, 'Connecting to the game video...'),
      VideoState.noFeed => _note(t, 'No game video. ${_m.detail}'),
      VideoState.error => Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          _note(t, 'Game video failed. ${_m.detail}'),
          SizedBox(height: t.space('x2')),
          PanelButton(
            'Retry',
            _m.retry,
            key: const ValueKey('video-retry'),
            large: true,
            semanticLabel: 'Retry the game video',
          ),
        ],
      ),
      VideoState.stopped => _note(
        t,
        'Game video paused while the window is hidden.',
      ),
    };
    return Container(
      key: big ? const ValueKey('video-full-box') : const ValueKey('video-box'),
      alignment: Alignment.center,
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: t.color('inset'),
        borderRadius: BorderRadius.circular(big ? 0 : t.radius('lg')),
        border: big ? null : Border.all(color: t.color('line')),
      ),
      child: inner,
    );
  }

  Widget _chip(Tokens t, String text) => Container(
    margin: EdgeInsets.all(t.space('x2')),
    padding: EdgeInsets.symmetric(
      horizontal: t.space('x2'),
      vertical: t.space('x1'),
    ),
    decoration: BoxDecoration(
      color: t.color('inset').withValues(alpha: 0.85),
      borderRadius: BorderRadius.circular(t.radius('sm')),
    ),
    child: Semantics(
      liveRegion: true,
      label: text,
      child: ExcludeSemantics(
        child: Text(
          text,
          style: TextStyle(color: t.color('warn'), fontSize: t.type('small')),
        ),
      ),
    ),
  );

  Widget _overlay(BuildContext context, Tokens t) {
    final o = LiveOverlayScope.of(context);
    if (o == null) return const SizedBox.shrink();
    final small = TextStyle(color: t.color('text'), fontSize: t.type('small'));
    return Align(
      alignment: Alignment.bottomLeft,
      child: Container(
        key: const ValueKey('video-overlay'),
        width: double.infinity,
        padding: EdgeInsets.all(t.space('x2')),
        color: t.color('inset').withValues(alpha: 0.72),
        child: ExcludeSemantics(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '${o.name}  ${o.line}',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: small.copyWith(color: t.color('gold')),
              ),
              if (o.activity.isNotEmpty)
                Text(
                  o.activity,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: small,
                ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final has = _img != null;
    // The app shell sits above the navigator today (app.dart builds Shell in WidgetsApp.builder), so there is nothing
    // to push a route onto; the button then stays hidden instead of failing. Needs: Shell under the navigator.
    final canFull = Navigator.maybeOf(context) != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: t.space('x2'),
          runSpacing: t.space('x1'),
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text('Game', style: dim),
            if (has) ...[
              PanelButton(
                _fill ? 'Fit' : 'Fill',
                () => setState(() => _fill = !_fill),
                key: const ValueKey('video-fit'),
                semanticLabel: _fill
                    ? 'Show the whole game picture'
                    : 'Fill the box with the game picture',
              ),
              PanelButton(
                _info ? 'Hide info' : 'Show info',
                () => setState(() => _info = !_info),
                key: const ValueKey('video-info'),
              ),
              if (canFull)
                PanelButton(
                  'Fullscreen',
                  _openFull,
                  key: const ValueKey('video-fullscreen'),
                  semanticLabel: 'Show the game video fullscreen',
                ),
            ],
          ],
        ),
        SizedBox(height: t.space('x1')),
        AspectRatio(
          aspectRatio: widget.policy.aspect,
          child: _picture(context, big: false),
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

/// Fullscreen route: the same picture on the whole window; Escape or the Close button closes it.
class _FullView extends StatelessWidget {
  const _FullView({
    required this.tick,
    required this.picture,
    required this.onClose,
  });
  final ValueNotifier<int> tick;
  final Widget Function(BuildContext, {required bool big}) picture;
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Focus(
      autofocus: true,
      onKeyEvent: (_, e) {
        if (e is KeyDownEvent && e.logicalKey == LogicalKeyboardKey.escape) {
          onClose();
          return KeyEventResult.handled;
        }
        return KeyEventResult.ignored;
      },
      child: ColoredBox(
        color: t.color('bg'),
        child: Stack(
          children: [
            Positioned.fill(
              child: ListenableBuilder(
                listenable: tick,
                builder: (c, _) => picture(c, big: true),
              ),
            ),
            Positioned(
              top: t.space('x3'),
              right: t.space('x3'),
              child: PanelButton(
                'Close',
                onClose,
                key: const ValueKey('video-full-close'),
                semanticLabel: 'Leave fullscreen',
              ),
            ),
          ],
        ),
      ),
    );
  }
}
