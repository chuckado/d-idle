// Rarity glow for the item tooltip: a soft halo outside a rounded box, a bright rim and a slow shimmer that travels
// around the perimeter. Premultiplied alpha out. uPulse (0..1) breathes the halo; uTime moves the shimmer.
#version 460 core
#include <flutter/runtime_effect.glsl>

uniform vec2 uSize;     // size of the painted rect (box plus padding on all sides)
uniform float uPad;     // padding around the box, the room the halo has
uniform vec4 uColor;    // rarity colour, straight alpha
uniform float uTime;    // seconds, frozen when the budget says no
uniform float uPulse;   // 0..1
uniform float uStrength; // per-rarity strength

out vec4 fragColor;

float sdRoundBox(vec2 p, vec2 b, float r) {
  vec2 q = abs(p) - b + r;
  return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - r;
}

void main() {
  vec2 p = FlutterFragCoord().xy - uSize * 0.5;
  float d = sdRoundBox(p, uSize * 0.5 - uPad, 8.0);
  float halo = exp(-max(d, 0.0) / (uPad * 0.36)) * (0.65 + 0.35 * uPulse);
  halo *= 1.0 - smoothstep(uPad * 0.45, uPad, d); // the rect's edge must not show
  float rim = exp(-abs(d) / 1.6) * 0.9;
  float ang = atan(p.y, p.x);
  float shimmer = 0.5 + 0.5 * sin(ang * 2.0 - uTime * 1.6);
  shimmer = pow(shimmer, 6.0);
  float a = (halo * 1.5 + rim * (0.35 + 0.65 * shimmer)) * uStrength;
  a = clamp(a, 0.0, 1.0);
  // inside the box the card covers us anyway; fade to zero there so the halo never tints the text
  a *= smoothstep(-1.0, 1.5, d);
  vec3 hot = mix(uColor.rgb, vec3(1.0), 0.35 * shimmer * rim);
  fragColor = vec4(hot * a, a);
}
