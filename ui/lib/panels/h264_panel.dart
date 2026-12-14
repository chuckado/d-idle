// The Video panel with a choice of source (card h264prod-app): H.264 when the server advertises it and a player is available,
// else the MJPEG [VideoPanel], and a fall back to MJPEG for the rest of the visit when H.264 fails (rules and the table of
// reasons: state/video_source.dart [VideoFallback]). Leaving the Live section disposes this widget: the model stops, the
// player is disposed and the connection closes, which also stops the server's capture.
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../effects/budget.dart';
import '../state/video_model.dart';
import '../state/video_source.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';
import 'video_panel.dart';
import 'video_parts.dart';

/// Picks the source once per visit. [h264] null (a build without the player, tests) means MJPEG only.
class AutoVideoPanel extends StatefulWidget {
  const AutoVideoPanel({
    super.key,
    required this.mjpeg,
    this.h264,
    this.makeBackend,
    this.policy = const VideoPolicy(),
    this.h264Policy = const H264Policy(),
  });

  final FrameSource mjpeg;
  final H264Setup? h264;
  final H264Backend Function()? makeBackend;
  final VideoPolicy policy;
  final H264Policy h264Policy;

  @override
  State<AutoVideoPanel> createState() => _AutoVideoPanelState();
}

class _AutoVideoPanelState extends State<AutoVideoPanel> {
  // null: still asking the server; false: MJPEG; true: H.264
  bool? _h264;
  Uri? _url;
  VideoFallback? fellBackBecause;

  @override
  void initState() {
    super.initState();
    final setup = widget.h264;
    if (setup == null || widget.makeBackend == null) {
      _h264 = false;
      fellBackBecause = VideoFallback.noCapability;
      return;
    }
    setup.caps().then((c) {
      if (!mounted) return;
      setState(() {
        _h264 = c.h264;
        if (c.h264) {
          _url = setup.url(c);
        } else {
          fellBackBecause = VideoFallback.noCapability;
        }
      });
    });
  }

  // May be called while the child builds (a player that cannot be created fails in its first build): switch after it.
  void _fallBack(VideoFallback why) => scheduleMicrotask(() {
    if (!mounted) return;
    setState(() {
      _h264 = false;
      fellBackBecause = why;
    });
  });

  @override
  Widget build(BuildContext context) {
    switch (_h264) {
      case null:
        return _Frame(
          child: videoNote(
            TokenScope.of(context),
            'Connecting to the game video...',
          ),
        );
      case true:
        return H264VideoPanel(
          key: const ValueKey('video-h264'),
          setup: widget.h264!,
          url: _url!,
          makeBackend: widget.makeBackend!,
          policy: widget.h264Policy,
          aspect: widget.policy.aspect,
          onFallback: _fallBack,
        );
      case false:
        return VideoPanel(
          key: const ValueKey('video-mjpeg'),
          source: widget.mjpeg,
          policy: widget.policy,
        );
    }
  }
}

class _Frame extends StatelessWidget {
  const _Frame({required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Game',
          style: TextStyle(
            color: t.color('textDim'),
            fontSize: t.type('small'),
          ),
        ),
        SizedBox(height: t.space('x1')),
        AspectRatio(
          aspectRatio: 4 / 3,
          child: Container(
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: t.color('inset'),
              borderRadius: BorderRadius.circular(t.radius('lg')),
              border: Border.all(color: t.color('line')),
            ),
            child: child,
          ),
        ),
      ],
    );
  }
}

class H264VideoPanel extends StatefulWidget {
  const H264VideoPanel({
    super.key,
    required this.setup,
    required this.url,
    required this.makeBackend,
    required this.onFallback,
    this.policy = const H264Policy(),
    this.aspect = 4 / 3,
  });

  final H264Setup setup;
  final Uri url;
  final H264Backend Function() makeBackend;
  final void Function(VideoFallback why) onFallback;
  final H264Policy policy;
  final double aspect;

  @override
  State<H264VideoPanel> createState() => _H264VideoPanelState();
}

class _H264VideoPanelState extends State<H264VideoPanel>
    with WidgetsBindingObserver {
  late final H264Model _m;
  EffectsBudget? _budget;
  bool _fill = false, _info = true, _full = false, _inDeps = false;
  final _tick = ValueNotifier<int>(0); // the fullscreen route listens

  /// Resumed and inactive (unfocused but visible) play; hidden, paused and detached (minimized or hidden) do not.
  static bool _shownIn(AppLifecycleState? s) =>
      s == null ||
      s == AppLifecycleState.resumed ||
      s == AppLifecycleState.inactive;

  static bool _shownNow() => _shownIn(WidgetsBinding.instance.lifecycleState);

  @override
  void initState() {
    super.initState();
    _m = H264Model(
      makeBackend: widget.makeBackend,
      url: widget.url,
      headers: widget.setup.headers,
      policy: widget.policy,
      onFallback: widget.onFallback,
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
    // same "on screen" rule as the MJPEG panel (panels/video_panel.dart)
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
    if (mounted && !_inDeps) setState(() {});
    _tick.value++;
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _budget?.removeListener(_onBudget);
    _m.removeListener(_onModel);
    _m.dispose();
    _tick.dispose();
    super.dispose();
  }

  void _openFull() {
    setState(() => _full = true);
    Navigator.of(context)
        .push<void>(
          PageRouteBuilder<void>(
            opaque: true,
            pageBuilder: (c, _, _) => FullVideoView(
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

  Widget _picture(BuildContext context, {required bool big}) {
    final t = TokenScope.of(context);
    final b = _m.backend;
    final Widget inner = switch (_m.state) {
      VideoState.live when b != null => Stack(
        fit: StackFit.expand,
        children: [
          RepaintBoundary(child: b.surface(fill: _fill)),
          if (_info) videoInfoOverlay(context, t),
        ],
      ),
      _ when _m.reconnecting => videoNote(t, 'Reconnecting...'),
      VideoState.stopped => videoNote(
        t,
        'Game video paused while the window is hidden.',
      ),
      // the picture is also what connects; keep the surface mounted while connecting so the first frame shows at once
      _ when b != null => Stack(
        fit: StackFit.expand,
        children: [
          b.surface(fill: _fill),
          Center(child: videoNote(t, 'Connecting to the game video...')),
        ],
      ),
      _ => videoNote(t, 'Connecting to the game video...'),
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

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final has = _m.state == VideoState.live;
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
          aspectRatio: widget.aspect,
          child: _picture(context, big: false),
        ),
      ],
    );
  }
}
