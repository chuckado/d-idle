// Vector icons drawn as paths on a 24x24 grid: item kinds and UI glyphs. No bitmaps, no icon font.
import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

enum Glyph {
  sword,
  axe,
  bow,
  shield,
  helm,
  boots,
  gloves,
  ring,
  amulet,
  jewel,
  rune,
  info,
  play,
  pause,
  town,
  compass,
  more,
  check,
  hourglass,
  lock,
  skull,
  coin,
  pin,
  flame,
  sparkle,
  sell,
  tidy,
  scroll,
  heart,
  drop,
  star,
  dot,
}

Glyph glyphForKind(String kind) => switch (kind) {
  'sword' => Glyph.sword,
  'axe' => Glyph.axe,
  'bow' => Glyph.bow,
  'shield' => Glyph.shield,
  'helm' => Glyph.helm,
  'boots' => Glyph.boots,
  'gloves' => Glyph.gloves,
  'ring' => Glyph.ring,
  'amulet' => Glyph.amulet,
  'jewel' => Glyph.jewel,
  'rune' => Glyph.rune,
  _ => Glyph.dot,
};

/// A crisp, stroked vector icon. [fill] adds a translucent body fill for the item glyphs.
class GlyphIcon extends StatelessWidget {
  const GlyphIcon(
    this.glyph, {
    super.key,
    this.size = 18,
    required this.color,
    this.fill = false,
    this.semanticLabel,
  });
  final Glyph glyph;
  final double size;
  final Color color;
  final bool fill;
  final String? semanticLabel;

  @override
  Widget build(BuildContext context) {
    final icon = SizedBox.square(
      dimension: size,
      child: CustomPaint(painter: _GlyphPainter(glyph, color, fill)),
    );
    return semanticLabel == null
        ? ExcludeSemantics(child: icon)
        : Semantics(label: semanticLabel, image: true, child: icon);
  }
}

class _GlyphPainter extends CustomPainter {
  _GlyphPainter(this.g, this.color, this.fill);
  final Glyph g;
  final Color color;
  final bool fill;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.scale(size.width / 24);
    final s = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = size.width >= 32 ? 1.4 : 1.8
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round;
    final f = Paint()..color = color.withValues(alpha: fill ? 0.18 : 0);
    final solid = Paint()..color = color;
    void both(Path p) {
      if (fill) canvas.drawPath(p, f);
      canvas.drawPath(p, s);
    }

    switch (g) {
      case Glyph.sword:
        both(
          Path()
            ..moveTo(19.5, 3)
            ..lineTo(21, 3)
            ..lineTo(21, 4.5)
            ..lineTo(10, 15.5)
            ..lineTo(8.5, 14)
            ..close(),
        );
        canvas.drawLine(const Offset(6, 12), const Offset(12, 18), s);
        canvas.drawLine(const Offset(8.6, 15.4), const Offset(4, 20), s);
        canvas.drawCircle(const Offset(3.6, 20.4), 1.2, solid);
      case Glyph.axe:
        canvas.drawLine(const Offset(5, 21), const Offset(15.5, 6.5), s);
        both(
          Path()
            ..moveTo(13, 4)
            ..quadraticBezierTo(17, 1.5, 21.5, 4.5)
            ..quadraticBezierTo(21, 10, 17.5, 12.5)
            ..quadraticBezierTo(16.5, 8.5, 13, 8)
            ..close(),
        );
      case Glyph.bow:
        both(
          Path()
            ..moveTo(6, 3)
            ..quadraticBezierTo(21, 4, 21, 18)
            ..lineTo(19.5, 19.5)
            ..quadraticBezierTo(18.5, 6, 4.5, 4.5)
            ..close(),
        );
        canvas.drawLine(
          const Offset(5, 4),
          const Offset(20, 19),
          s..strokeWidth = 1,
        );
        s.strokeWidth = size.width >= 32 ? 1.4 : 1.8;
        canvas.drawLine(const Offset(3, 21), const Offset(14, 10), s);
        canvas.drawPath(
          Path()
            ..moveTo(14, 10)
            ..lineTo(14, 13)
            ..moveTo(14, 10)
            ..lineTo(11, 10),
          s,
        );
      case Glyph.shield:
        both(
          Path()
            ..moveTo(12, 2.5)
            ..lineTo(20, 5.5)
            ..quadraticBezierTo(20, 16, 12, 21.5)
            ..quadraticBezierTo(4, 16, 4, 5.5)
            ..close(),
        );
        canvas.drawLine(const Offset(12, 6), const Offset(12, 17.5), s);
        canvas.drawLine(const Offset(7.5, 10), const Offset(16.5, 10), s);
      case Glyph.helm:
        both(
          Path()
            ..moveTo(4, 19)
            ..lineTo(4, 11)
            ..quadraticBezierTo(4, 3.5, 12, 3.5)
            ..quadraticBezierTo(20, 3.5, 20, 11)
            ..lineTo(20, 19)
            ..lineTo(14, 19)
            ..lineTo(14, 12)
            ..lineTo(10, 12)
            ..lineTo(10, 19)
            ..close(),
        );
        canvas.drawLine(const Offset(12, 3.5), const Offset(12, 8), s);
      case Glyph.boots:
        both(
          Path()
            ..moveTo(7, 3)
            ..lineTo(14, 3)
            ..lineTo(14, 13)
            ..lineTo(20, 15.5)
            ..quadraticBezierTo(21.5, 16.5, 21, 20)
            ..lineTo(5, 20)
            ..lineTo(5.5, 13)
            ..close(),
        );
        canvas.drawLine(const Offset(7, 7), const Offset(14, 7), s);
      case Glyph.gloves:
        both(
          Path()
            ..moveTo(7, 21)
            ..lineTo(7, 14)
            ..lineTo(4, 10.5)
            ..quadraticBezierTo(4.5, 8.5, 6.5, 9.5)
            ..lineTo(8, 11)
            ..lineTo(8, 4.5)
            ..quadraticBezierTo(9.25, 3, 10.5, 4.5)
            ..lineTo(10.5, 10)
            ..lineTo(10.5, 3.5)
            ..quadraticBezierTo(11.75, 2, 13, 3.5)
            ..lineTo(13, 10)
            ..lineTo(13, 4.5)
            ..quadraticBezierTo(14.25, 3, 15.5, 4.5)
            ..lineTo(15.5, 10.5)
            ..lineTo(15.5, 6.5)
            ..quadraticBezierTo(16.75, 5, 18, 6.5)
            ..lineTo(18, 15)
            ..quadraticBezierTo(17, 18, 16, 18.5)
            ..lineTo(16, 21)
            ..close(),
        );
      case Glyph.ring:
        if (fill) canvas.drawCircle(const Offset(12, 14), 6.5, f);
        canvas.drawCircle(const Offset(12, 14), 6.5, s);
        both(
          Path()
            ..moveTo(12, 3)
            ..lineTo(15, 6)
            ..lineTo(12, 8.5)
            ..lineTo(9, 6)
            ..close(),
        );
      case Glyph.amulet:
        canvas.drawPath(
          Path()
            ..moveTo(5, 3)
            ..quadraticBezierTo(12, 13, 19, 3),
          s,
        );
        both(
          Path()
            ..moveTo(12, 10.5)
            ..lineTo(16, 15)
            ..lineTo(12, 21)
            ..lineTo(8, 15)
            ..close(),
        );
        canvas.drawCircle(const Offset(12, 15.5), 1.3, solid);
      case Glyph.jewel:
        both(
          Path()
            ..moveTo(7, 4)
            ..lineTo(17, 4)
            ..lineTo(21, 9)
            ..lineTo(12, 21)
            ..lineTo(3, 9)
            ..close(),
        );
        canvas.drawPath(
          Path()
            ..moveTo(3, 9)
            ..lineTo(21, 9)
            ..moveTo(9.5, 4)
            ..lineTo(8, 9)
            ..lineTo(12, 21)
            ..lineTo(16, 9)
            ..lineTo(14.5, 4),
          s..strokeWidth = 1.1,
        );
      case Glyph.rune:
        both(
          Path()
            ..moveTo(7, 3)
            ..lineTo(17, 3)
            ..quadraticBezierTo(20, 3, 20, 6)
            ..lineTo(19, 19)
            ..quadraticBezierTo(18.5, 21, 16, 21)
            ..lineTo(8, 21)
            ..quadraticBezierTo(5.5, 21, 5, 19)
            ..lineTo(4, 6)
            ..quadraticBezierTo(4, 3, 7, 3)
            ..close(),
        );
        canvas.drawPath(
          Path()
            ..moveTo(10, 7)
            ..lineTo(10, 17)
            ..moveTo(10, 9)
            ..lineTo(15, 12)
            ..lineTo(10, 15),
          s,
        );
      case Glyph.info:
        canvas.drawCircle(const Offset(12, 12), 9, s);
        canvas.drawLine(const Offset(12, 11), const Offset(12, 16.5), s);
        canvas.drawCircle(const Offset(12, 7.6), 1.2, solid);
      case Glyph.play:
        canvas.drawPath(
          Path()
            ..moveTo(7.5, 4.5)
            ..lineTo(19, 12)
            ..lineTo(7.5, 19.5)
            ..close(),
          solid,
        );
      case Glyph.pause:
        canvas.drawRRect(
          RRect.fromLTRBR(6, 4.5, 10, 19.5, const Radius.circular(1.2)),
          solid,
        );
        canvas.drawRRect(
          RRect.fromLTRBR(14, 4.5, 18, 19.5, const Radius.circular(1.2)),
          solid,
        );
      case Glyph.town:
        both(
          Path()
            ..moveTo(3.5, 20.5)
            ..lineTo(3.5, 10)
            ..lineTo(12, 3.5)
            ..lineTo(20.5, 10)
            ..lineTo(20.5, 20.5)
            ..close(),
        );
        canvas.drawPath(
          Path()
            ..moveTo(9.5, 20.5)
            ..lineTo(9.5, 15)
            ..arcToPoint(
              const Offset(14.5, 15),
              radius: const Radius.circular(2.5),
            )
            ..lineTo(14.5, 20.5),
          s,
        );
      case Glyph.compass:
        canvas.drawCircle(const Offset(12, 12), 9, s);
        canvas.drawPath(
          Path()
            ..moveTo(15.5, 8.5)
            ..lineTo(13.4, 13.4)
            ..lineTo(8.5, 15.5)
            ..lineTo(10.6, 10.6)
            ..close(),
          solid,
        );
      case Glyph.more:
        for (final x in [6.0, 12.0, 18.0]) {
          canvas.drawCircle(Offset(x, 12), 1.7, solid);
        }
      case Glyph.check:
        canvas.drawPath(
          Path()
            ..moveTo(5, 12.5)
            ..lineTo(10, 17.5)
            ..lineTo(19.5, 7),
          s..strokeWidth = 2.2,
        );
      case Glyph.hourglass:
        both(
          Path()
            ..moveTo(6.5, 3.5)
            ..lineTo(17.5, 3.5)
            ..lineTo(17.5, 6)
            ..quadraticBezierTo(17, 10, 13, 12)
            ..quadraticBezierTo(17, 14, 17.5, 18)
            ..lineTo(17.5, 20.5)
            ..lineTo(6.5, 20.5)
            ..lineTo(6.5, 18)
            ..quadraticBezierTo(7, 14, 11, 12)
            ..quadraticBezierTo(7, 10, 6.5, 6)
            ..close(),
        );
      case Glyph.lock:
        canvas.drawRRect(
          RRect.fromLTRBR(5, 10.5, 19, 20.5, const Radius.circular(2)),
          s,
        );
        canvas.drawPath(
          Path()
            ..moveTo(8, 10.5)
            ..lineTo(8, 7.5)
            ..arcToPoint(
              const Offset(16, 7.5),
              radius: const Radius.circular(4),
            )
            ..lineTo(16, 10.5),
          s,
        );
      case Glyph.skull:
        both(
          Path()
            ..moveTo(12, 3)
            ..quadraticBezierTo(20, 3, 20, 11)
            ..quadraticBezierTo(20, 14.5, 17, 15.5)
            ..lineTo(17, 19.5)
            ..lineTo(7, 19.5)
            ..lineTo(7, 15.5)
            ..quadraticBezierTo(4, 14.5, 4, 11)
            ..quadraticBezierTo(4, 3, 12, 3)
            ..close(),
        );
        canvas.drawCircle(const Offset(9, 11), 2, solid);
        canvas.drawCircle(const Offset(15, 11), 2, solid);
        canvas.drawLine(
          const Offset(12, 16.5),
          const Offset(12, 19.5),
          s..strokeWidth = 1.2,
        );
      case Glyph.coin:
        both(
          Path()..addOval(
            Rect.fromCircle(center: const Offset(12, 12), radius: 8.5),
          ),
        );
        canvas.drawCircle(const Offset(12, 12), 5, s..strokeWidth = 1.1);
      case Glyph.pin:
        both(
          Path()
            ..moveTo(12, 21.5)
            ..quadraticBezierTo(5, 14, 5, 9.5)
            ..arcToPoint(
              const Offset(19, 9.5),
              radius: const Radius.circular(7),
            )
            ..quadraticBezierTo(19, 14, 12, 21.5)
            ..close(),
        );
        canvas.drawCircle(const Offset(12, 9.5), 2.4, solid);
      case Glyph.flame:
        both(
          Path()
            ..moveTo(12, 2.5)
            ..quadraticBezierTo(19, 9, 18.5, 14.5)
            ..quadraticBezierTo(18, 21, 12, 21.5)
            ..quadraticBezierTo(6, 21, 5.5, 15)
            ..quadraticBezierTo(5.5, 11, 9, 8.5)
            ..quadraticBezierTo(9, 12, 11, 13)
            ..quadraticBezierTo(10.5, 7, 12, 2.5)
            ..close(),
        );
      case Glyph.sparkle:
        final p = Path();
        for (var i = 0; i < 8; i++) {
          final a = i * math.pi / 4 - math.pi / 2;
          final r = i.isEven ? 9.0 : 2.6;
          final o = Offset(12 + r * math.cos(a), 12 + r * math.sin(a));
          i == 0 ? p.moveTo(o.dx, o.dy) : p.lineTo(o.dx, o.dy);
        }
        both(p..close());
      case Glyph.sell:
        both(
          Path()
            ..addOval(Rect.fromCircle(center: const Offset(9, 14), radius: 6)),
        );
        canvas.drawPath(
          Path()
            ..moveTo(14, 4.5)
            ..lineTo(20, 4.5)
            ..lineTo(20, 10.5)
            ..moveTo(20, 4.5)
            ..lineTo(13.5, 11),
          s,
        );
      case Glyph.tidy:
        for (final y in [6.0, 12.0, 18.0]) {
          canvas.drawRRect(
            RRect.fromLTRBR(4, y - 2, 20, y + 2, const Radius.circular(1.5)),
            s,
          );
        }
      case Glyph.scroll:
        both(
          Path()
            ..moveTo(6, 4)
            ..lineTo(18, 4)
            ..quadraticBezierTo(20, 4, 20, 6)
            ..lineTo(20, 18)
            ..quadraticBezierTo(20, 20, 18, 20)
            ..lineTo(6, 20)
            ..quadraticBezierTo(4, 20, 4, 18)
            ..lineTo(4, 6)
            ..quadraticBezierTo(4, 4, 6, 4)
            ..close(),
        );
        for (final y in [9.0, 12.5, 16.0]) {
          canvas.drawLine(
            Offset(8, y),
            Offset(y == 16 ? 13 : 16, y),
            s..strokeWidth = 1.3,
          );
        }
      case Glyph.heart:
        both(
          Path()
            ..moveTo(12, 20)
            ..cubicTo(2, 13, 3, 4.5, 8.5, 4.5)
            ..quadraticBezierTo(11, 4.5, 12, 7.5)
            ..quadraticBezierTo(13, 4.5, 15.5, 4.5)
            ..cubicTo(21, 4.5, 22, 13, 12, 20)
            ..close(),
        );
      case Glyph.drop:
        both(
          Path()
            ..moveTo(12, 3)
            ..quadraticBezierTo(19, 11.5, 19, 14.5)
            ..arcToPoint(
              const Offset(5, 14.5),
              radius: const Radius.circular(7),
            )
            ..quadraticBezierTo(5, 11.5, 12, 3)
            ..close(),
        );
      case Glyph.star:
        final p = Path();
        for (var i = 0; i < 10; i++) {
          final a = i * math.pi / 5 - math.pi / 2;
          final r = i.isEven ? 9.0 : 4.0;
          final o = Offset(12 + r * math.cos(a), 12.5 + r * math.sin(a));
          i == 0 ? p.moveTo(o.dx, o.dy) : p.lineTo(o.dx, o.dy);
        }
        both(p..close());
      case Glyph.dot:
        canvas.drawCircle(const Offset(12, 12), 4, solid);
    }
  }

  @override
  bool shouldRepaint(_GlyphPainter old) =>
      old.g != g || old.color != color || old.fill != fill;
}
