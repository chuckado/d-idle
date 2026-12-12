// IDEA 4: idle mode. A small frameless always-on-top window in a bottom corner: the data strip (hero, area, XP/h, deaths, potions, gold,
// needs-you count) from the same API the app uses, and above it, when expanded, the embedded game feed. Collapsed: no feed connection at all.
import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';

import 'api.dart';
import 'feed.dart';
import 'theme.dart';
import 'win.dart';

class IdleView extends StatefulWidget {
  const IdleView({super.key, required this.api, required this.expanded, required this.onExpanded, required this.onExit, required this.fps});
  final Api api;
  final bool expanded;
  final ValueChanged<bool> onExpanded;
  final VoidCallback onExit;
  final int fps;
  @override
  State<IdleView> createState() => _IdleViewState();
}

class _IdleViewState extends State<IdleView> {
  Map<String, dynamic> hero = {}, glance = {};
  MjpegFeed? feed;
  String corner = 'br';

  @override
  void initState() {
    super.initState();
    _refresh();
    unawaited(widget.api.watch(_refresh)); // SSE `change` -> two small GETs; nothing else runs while collapsed
    _syncFeed();
  }

  @override
  void didUpdateWidget(IdleView o) {
    super.didUpdateWidget(o);
    _syncFeed();
  }

  void _syncFeed() {
    if (widget.expanded && feed == null) {
      feed = MjpegFeed(apiBase, fps: widget.fps, decodeWidth: int.tryParse(Platform.environment['DECODE_W'] ?? '') ?? 440)..start();
    } else if (!widget.expanded && feed != null) {
      feed!.stop();
      feed = null;
    }
  }

  Future<void> _refresh() async {
    try {
      final h = await widget.api.getJson('/api/hero'), g = await widget.api.getJson('/api/glance');
      if (mounted) setState(() { hero = h; glance = g; });
    } catch (_) {}
  }

  @override
  void dispose() {
    feed?.stop();
    super.dispose();
  }

  String _k(num? n) => n == null ? 'n/a' : (n >= 1000 ? '${(n / 1000).toStringAsFixed(1)}k' : '$n');

  @override
  Widget build(BuildContext context) {
    final needs = (glance['needs'] as List? ?? const []).length;
    final prog = glance['progress'] as Map? ?? const {};
    final sup = ((glance['health'] as Map?)?['supplies'] as Map?)?['word'] ?? '?';
    final sentence = glance['sentence'] as Map? ?? const {};
    Widget chip(String t, {Color c = text2}) => Text(t, style: ts(11.5, color: c));
    return Container(
      decoration: BoxDecoration(color: const Color(0xF2171310), border: Border.all(color: line), borderRadius: BorderRadius.circular(10)),
      clipBehavior: Clip.antiAlias,
      child: Column(children: [
        if (widget.expanded)
          Expanded(child: feed == null ? const SizedBox() : FeedView(feed: feed!, hud: false)),
        GestureDetector(
          behavior: HitTestBehavior.opaque,
          onPanStart: (_) => Win.drag(),
          onDoubleTap: () => widget.onExpanded(!widget.expanded),
          child: SizedBox(
            height: Win.stripH,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12),
              child: Row(children: [
                Expanded(
                  child: Column(mainAxisAlignment: MainAxisAlignment.center, crossAxisAlignment: CrossAxisAlignment.start, children: [
                    Text('${hero['name'] ?? '...'}  Lv ${hero['level'] ?? '?'} ${hero['class'] ?? ''}  in ${hero['area'] ?? '?'}',
                        style: ts(13, w: FontWeight.w600), maxLines: 1, overflow: TextOverflow.ellipsis),
                    const SizedBox(height: 3),
                    Row(children: [
                      chip('${_k(prog['xpPerHour'] as num?)} xp/h'),
                      const SizedBox(width: 8),
                      chip('deaths n/a'), // not in /api/glance or /api/hero today: see the doc
                      const SizedBox(width: 8),
                      chip('potions $sup'),
                      const SizedBox(width: 8),
                      chip('${hero['gold'] ?? '?'} g', c: accent),
                      const SizedBox(width: 8),
                      chip('$needs needs you', c: needs > 0 ? bad : good),
                    ]),
                    if ('${sentence['word'] ?? ''}'.isNotEmpty) const SizedBox(height: 0),
                  ]),
                ),
                _btn(widget.expanded ? 'v' : '^', () => widget.onExpanded(!widget.expanded)),
                const SizedBox(width: 4),
                _btn(corner == 'br' ? '<' : '>', () async {
                  corner = corner == 'br' ? 'bl' : 'br';
                  await Win.dock(corner);
                  setState(() {});
                }),
                const SizedBox(width: 4),
                _btn('x', widget.onExit),
              ]),
            ),
          ),
        ),
      ]),
    );
  }

  Widget _btn(String t, VoidCallback f) => GestureDetector(
        onTap: f,
        child: Container(width: 22, height: 22, alignment: Alignment.center, decoration: BoxDecoration(border: Border.all(color: line), borderRadius: BorderRadius.circular(4)), child: Text(t, style: ts(12, color: text2))),
      );
}
