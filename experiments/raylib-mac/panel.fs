#version 330
// Rounded panel: vertical gradient fill, border ring, drop shadow and an animated halo, all from one signed distance.
in vec2 fragTexCoord;
in vec4 fragColor;
uniform sampler2D texture0;
uniform vec2 sz;
uniform float pad, rad, bw, glow, shadow, tm, tint;
uniform vec4 ctop, cbot, cborder, cglow;
out vec4 finalColor;
float sdr(vec2 p, vec2 b, float r) { vec2 q = abs(p) - b + r; return min(max(q.x, q.y), 0.0) + length(max(q, 0.0)) - r; }
void main() {
    vec2 p = (fragTexCoord - 0.5) * (sz + 2.0 * pad);
    float d = sdr(p, sz * 0.5, rad);
    float cov = 1.0 - smoothstep(-0.5, 0.5, d);
    float inner = 1.0 - smoothstep(-0.5, 0.5, d + bw);
    vec4 acc = vec4(0.0);
    if (shadow > 0.0) {
        float ds = sdr(p - vec2(0.0, shadow * 0.35), sz * 0.5, rad);
        acc = vec4(0.0, 0.0, 0.0, 0.55 * exp(-max(ds, 0.0) / (shadow * 0.45)) * (1.0 - smoothstep(pad - 10.0, pad, max(ds, 0.0))));
    }
    if (glow > 0.0) {
        float pulse = 0.78 + 0.22 * sin(tm * 3.0);
        float g = glow * cglow.a * pulse * exp(-max(d, 0.0) / 9.0) * (1.0 - smoothstep(pad - 14.0, pad, max(d, 0.0)));
        acc = vec4(cglow.rgb * g, g) + acc * (1.0 - g);
    }
    float gy = clamp((p.y + sz.y * 0.5) / sz.y, 0.0, 1.0);
    vec4 fill = mix(ctop, cbot, gy);
    // tint > 0: the border colour comes from the vertex colour, so a whole grid of cells shares one draw call and one set of uniforms
    vec4 bc = tint > 0.5 ? vec4(cborder.rgb * fragColor.rgb, cborder.a * fragColor.a) : cborder;
    float bm = bc.a * (1.0 - inner);
    vec3 sc = mix(fill.rgb, bc.rgb, bm);
    float sa = mix(fill.a, 1.0, bm) * cov;
    vec4 o = vec4(sc * sa, sa) + acc * (1.0 - sa);
    finalColor = vec4(o.rgb / max(o.a, 1e-4), o.a);
}
