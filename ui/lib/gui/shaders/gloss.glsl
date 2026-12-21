// The GPU shaders of the Vulkan renderer (vulkan_linux.gl): GLSL 450,
// compiled to SPIR-V by misc/gloss/ui/linux/shaders.sh (shaders/*.spv).
// They mirror metal_darwin.gl's MSL function by function, and so
// shade.gl: change all three together. Each entry is a variant of this
// file (-D VMAIN, FMAIN, FCOMPOSITE, FBACKDROP, FBLUR; SPECIAL for the
// blend modes that read the target, from a copy of it).
#version 450

#define PI 3.14159265358979

// The instances: 40 vec4s each (metal_darwin.gl's layout).
layout(std430, set = 0, binding = 0) readonly buffer Insts { vec4 v[]; } insts;
#define V(I, k) insts.v[(I) + uint(k)]
layout(set = 0, binding = 1) uniform sampler2D atlas;
layout(set = 0, binding = 2) uniform sampler2D colors;
// A group's texture, a backdrop, a blur's source, or the target's copy.
layout(set = 0, binding = 3) uniform sampler2D src;

// size: the screen in points; origin and target: the pass's texture, in
// screen pixels. m, params, shadow, offs: a group's effects (a blur's
// dir, sigma and radius are params.xyz w; offs: from the pass's texture
// to the one read, in pixels).
layout(push_constant) uniform PC {
	vec2 size; float scale; float time; vec2 origin; vec2 target;
	float m[20]; vec4 params; vec4 shadow; vec4 offs;
} pc;

#ifdef VMAIN
layout(location = 0) out vec2 vpt;
layout(location = 1) flat out uint vinst;
void main() {
	uint b0 = uint(gl_InstanceIndex) * 40u;
	vec4 b = insts.v[b0 + 3u];
	vec2 corner = vec2((gl_VertexIndex & 1) != 0 ? b.z : b.x, (gl_VertexIndex & 2) != 0 ? b.w : b.y);
	vec2 px = corner * pc.scale - pc.origin;
	gl_Position = vec4(px.x / pc.target.x * 2.0 - 1.0, px.y / pc.target.y * 2.0 - 1.0, 0.0, 1.0);
	vpt = corner;
	vinst = uint(gl_InstanceIndex);
}
#else
layout(location = 0) in vec2 vpt;
layout(location = 1) flat in uint vinst;
layout(location = 0) out vec4 outColor;

float clamp01(float x) { return clamp(x, 0.0, 1.0); }

vec4 mat(vec4 m) { return (m.x == 0 && m.y == 0 && m.z == 0 && m.w == 0) ? vec4(1, 0, 0, 1) : m; }

vec2 toLocal(vec2 p, vec4 m) {
	if (m.x == 1 && m.y == 0 && m.z == 0 && m.w == 1) return p;
	float det = m.x * m.w - m.y * m.z;
	if (abs(det) < 1e-12) return vec2(1e9);
	return vec2(m.w * p.x - m.z * p.y, -m.y * p.x + m.x * p.y) / det;
}

float sdBox(vec2 p, vec2 h, vec4 r, int corner) {
	float rad = (p.x < 0 && p.y < 0) ? r.x : (p.x >= 0 && p.y < 0) ? r.y : (p.x >= 0) ? r.z : r.w;
	rad = max(0.0, min(rad, min(h.x, h.y)));
	vec2 a = abs(p);
	if (corner == 1) {
		float d = max(a.x - h.x, a.y - h.y);
		return max(d, (a.x - h.x + a.y - h.y + rad) * sqrt(0.5));
	}
	vec2 q = a - h + rad;
	if (corner == 2 && q.x > 0 && q.y > 0) {
		vec2 q2 = q * q;
		return pow(q2.x * q2.x + q2.y * q2.y, 0.25) - rad;
	}
	return min(max(q.x, q.y), 0.0) + length(max(q, 0.0)) - rad;
}

vec4 cornerRadii(vec4 r, vec2 h) { float m = min(h.x, h.y); return min(r, vec4(m)); }

float perimeterOf(vec2 h, vec4 r) { return 4.0 * (h.x + h.y) - (2.0 - PI / 2.0) * (r.x + r.y + r.z + r.w); }

float perimPos(vec2 p, vec2 h, vec4 r) {
	float tl = r.x, tr = r.y, br = r.z, bl = r.w, q = PI / 2.0;
	float top = 2.0 * h.x - tl - tr, right = 2.0 * h.y - tr - br, bottom = 2.0 * h.x - br - bl, left = 2.0 * h.y - bl - tl;
	float c1 = top, c2 = c1 + q * tr + right, c3 = c2 + q * br + bottom, c4 = c3 + q * bl + left;
	if (p.x > h.x - tr && p.y < -h.y + tr) return c1 + clamp(atan(p.x - (h.x - tr), -(p.y - (-h.y + tr))), 0.0, q) * tr;
	if (p.x > h.x - br && p.y > h.y - br) return c2 + clamp(atan(p.y - (h.y - br), p.x - (h.x - br)), 0.0, q) * br;
	if (p.x < -h.x + bl && p.y > h.y - bl) return c3 + clamp(atan(-(p.x - (-h.x + bl)), p.y - (h.y - bl)), 0.0, q) * bl;
	if (p.x < -h.x + tl && p.y < -h.y + tl) return c4 + clamp(atan(-(p.y - (-h.y + tl)), -(p.x - (-h.x + tl))), 0.0, q) * tl;
	float dt = p.y + h.y, dr = h.x - p.x, db = h.y - p.y, dl = p.x + h.x;
	float m = min(min(dt, dr), min(db, dl));
	if (m == dt) return p.x - (-h.x + tl);
	if (m == dr) return c1 + q * tr + (p.y - (-h.y + tr));
	if (m == db) return c2 + q * br + ((h.x - br) - p.x);
	return c3 + q * bl + ((h.y - bl) - p.y);
}

float smooth1(float x) { float t = clamp01(x); return t * t * (3.0 - 2.0 * t); }

float toLin(float c) { return c <= 0.04045 ? c / 12.92 : pow((c + 0.055) / 1.055, 2.4); }
float fromLin(float c) { return c <= 0.0031308 ? c * 12.92 : 1.055 * pow(max(c, 0.0), 1.0 / 2.4) - 0.055; }
float cbrt1(float x) { return sign(x) * pow(abs(x), 1.0 / 3.0); }
vec3 toOklab(vec3 c) {
	float r = toLin(c.r), g = toLin(c.g), b = toLin(c.b);
	float l = cbrt1(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
	float m = cbrt1(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
	float s = cbrt1(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
	return vec3(0.2104542553 * l + 0.7936177850 * m - 0.0040720468 * s, 1.9779984951 * l - 2.4285922050 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.8086757660 * s);
}
vec3 fromOklab(vec3 o) {
	float l_ = o.x + 0.3963377774 * o.y + 0.2158037573 * o.z, m_ = o.x - 0.1055613458 * o.y - 0.0638541728 * o.z, s_ = o.x - 0.0894841775 * o.y - 1.2914855480 * o.z;
	float l3 = l_ * l_ * l_, m3 = m_ * m_ * m_, s3 = s_ * s_ * s_;
	return vec3(fromLin(4.0767416621 * l3 - 3.3077115913 * m3 + 0.2309699292 * s3), fromLin(-1.2684380046 * l3 + 2.6097574011 * m3 - 0.3413193965 * s3), fromLin(-0.0041960863 * l3 - 0.7034186147 * m3 + 1.7076147010 * s3));
}
vec4 mixOklab(vec4 x, vec4 y, float t) {
	vec3 a = x.a > 0 ? x.rgb / x.a : vec3(0), b = y.a > 0 ? y.rgb / y.a : vec3(0);
	float al = mix(x.a, y.a, t);
	return vec4(clamp(fromOklab(mix(toOklab(a), toOklab(b), t)), 0.0, 1.0) * al, al);
}

vec4 stopColor(uint I, int o, float tt) {
	int n = int(V(I, o).y);
	float s[8] = float[8](V(I, o+2).x, V(I, o+2).y, V(I, o+2).z, V(I, o+2).w, V(I, o+3).x, V(I, o+3).y, V(I, o+3).z, V(I, o+3).w);
	float t = tt;
	if (V(I, o+1).z > 0.5 && n > 1) {
		float span = s[n-1] - s[0];
		if (span > 0) t = s[0] + fract((t - s[0]) / span) * span;
	}
	if (n == 1 || t <= s[0]) return V(I, o+4);
	for (int i = 1; i < n; i++) {
		if (t <= s[i]) {
			float span = s[i] - s[i-1];
			float f = span <= 0 ? 1.0 : (t - s[i-1]) / span;
			if (V(I, o+1).w > 0.5) return mixOklab(V(I, o+4+i-1), V(I, o+4+i), f);
			return mix(V(I, o+4+i-1), V(I, o+4+i), f);
		}
	}
	return V(I, o+4+n-1);
}

vec4 palette(uint I, int o, float v, int from) {
	int n = int(V(I, o).y) - from;
	if (n <= 1) return V(I, o+4+min(from, int(V(I, o).y) - 1));
	float x = fract(v) * float(n);
	int i = int(floor(x));
	return mix(V(I, o+4+from+i%n), V(I, o+4+from+(i+1)%n), smooth1(fract(x)));
}

vec4 shadePaint(uint I, int o, vec2 p, vec2 h, float t) {
	int kind = int(V(I, o).x);
	float a = V(I, o).z, b = V(I, o).w, c = V(I, o+1).x;
	if (kind == 0) return vec4(0);
	if (kind == 1) return V(I, o+4);
	if (kind == 2) {
		vec2 d = vec2(sin(a), -cos(a));
		float l = max(1e-6, abs(h.x * d.x) + abs(h.y * d.y));
		return stopColor(I, o, dot(p, d) / (2.0 * l) + 0.5);
	}
	if (kind == 3) {
		vec2 cc = (vec2(a, b) - 0.5) * 2.0 * h;
		float far = max(max(length(vec2(-h.x, -h.y) - cc), length(vec2(h.x, -h.y) - cc)), max(length(h - cc), length(vec2(-h.x, h.y) - cc)));
		return stopColor(I, o, length(p - cc) / max(far, 1e-6));
	}
	if (kind == 4) {
		vec2 cc = (vec2(a, b) - 0.5) * 2.0 * h;
		return stopColor(I, o, fract((atan(p.x - cc.x, -(p.y - cc.y)) - c) / (2.0 * PI)));
	}
	float m = max(max(h.x, h.y), 1e-6);
	float sc = b > 0 ? b : 1.0;
	float sp = a;
	vec2 u = p / m * sc;
	int n = int(V(I, o).y);
	if (kind == 5) {
		float x = u.x * 1.5, y = u.y * 1.5, tt = t * sp * 0.35;
		for (int i = 0; i < 4; i++) {
			float fi = float(i);
			float nx = x + 0.6 * sin(y * 1.7 + tt + fi * 1.3);
			float ny = y + 0.6 * cos(x * 1.5 - tt * 0.8 + fi * 0.7);
			x = nx; y = ny;
		}
		return palette(I, o, 0.5 + 0.5 * sin(x + y + tt) * 0.5 + 0.25 * sin(x - y), 0);
	}
	if (kind == 6) {
		float r = length(u);
		float w = 0.5 + 0.5 * sin(r * 14.0 - t * sp * 4.0);
		float fade = exp(-r * 1.2);
		vec4 col = mix(V(I, o+4), V(I, o+4+min(1, n-1)), w * fade);
		if (n > 2) col = mix(col, V(I, o+6), pow(w, 8.0) * fade);
		return col;
	}
	if (kind == 7) {
		float tt = t * sp * 0.3;
		float band = sin(u.x * 2.5 + sin(u.y * 1.5 + tt * 1.3) * 1.2 + tt);
		float glow = exp(-abs(u.y + 0.3 * sin(u.x * 1.7 + tt)) * 2.2);
		return mix(V(I, o+4), palette(I, o, 0.5 + 0.5 * band, 1), glow);
	}
	if (kind == 8) {
		float tt = t * sp;
		float v = sin(u.x * 3.0 + tt) + sin(u.y * 3.0 + tt * 1.3) + sin((u.x + u.y) * 2.0 + tt * 0.7) + sin(length(u) * 4.0 - tt);
		return palette(I, o, v / 8.0 + 0.5, 0);
	}
	if (kind == 9) {
		float uu = (p.x + h.x) / max(2.0 * h.x, 1e-6);
		float pos = fract(t * sp * 0.5) * 3.0 - 1.0;
		float d = uu - pos;
		return mix(V(I, o+4), V(I, o+4+min(1, n-1)), exp(-d * d * 40.0));
	}
	return vec4(0);
}

float erf1(float x) {
	float s = sign(x), a = abs(x);
	float y = 1.0 + (0.278393 + (0.230389 + 0.078108 * (a * a)) * a) * a;
	y *= y;
	return s - s / (y * y);
}

float gaussian(float x, float sigma) { return exp(-(x * x) / (2.0 * sigma * sigma)) / (sqrt(2.0 * PI) * sigma); }

float shadowX(float x, float y, float sigma, float corner, vec2 h) {
	float delta = min(h.y - corner - abs(y), 0.0);
	float curved = h.x - corner + sqrt(max(0.0, corner * corner - delta * delta));
	float k = sqrt(0.5) / sigma;
	return 0.5 * (erf1((x + curved) * k) - erf1((x - curved) * k));
}

float shadowAt(vec2 p, vec2 h, float corner, float sigma) {
	float low = p.y - h.y, high = p.y + h.y;
	float start = clamp(-3.0 * sigma, low, high), end = clamp(3.0 * sigma, low, high);
	float stp = (end - start) / 4.0;
	float y = start + stp * 0.5, v = 0.0;
	for (int i = 0; i < 4; i++) { v += shadowX(p.x, p.y - y, sigma, corner, h) * gaussian(y, sigma) * stp; y += stp; }
	return v;
}

float borderMask(int style, float d, float s, float per, float bw, float aa) {
	if (style == 1) {
		float period = per / max(1.0, round(per / (bw * 5.0)));
		float into = fract(s / period) * period;
		return clamp01(min(into, 0.6 * period - into) / aa + 0.5);
	}
	if (style == 2) {
		float period = per / max(1.0, round(per / (bw * 2.0)));
		float along = (fract(s / period) - 0.5) * period;
		float across = d + bw / 2.0;
		return clamp01(0.5 - (length(vec2(along, across)) - bw / 2.0) / aa);
	}
	if (style == 3) {
		float dd = -d;
		return clamp01((bw / 3.0 - dd) / aa + 0.5) + clamp01((dd - 2.0 * bw / 3.0) / aa + 0.5);
	}
	return 1.0;
}

float quadRadius(vec2 p, vec4 r) { return (p.x < 0 && p.y < 0) ? r.x : (p.x >= 0 && p.y < 0) ? r.y : (p.x >= 0) ? r.z : r.w; }

vec4 sideBorders(uint I, vec4 col, vec2 l, vec2 h, vec4 r, float cov, float aa, int corner) {
	vec4 b = V(I, 9);
	float bt = b.x, br = b.y, bb = b.z, bl = b.w;
	vec2 ih = max(vec2(0), h - vec2(bl + br, bt + bb) / 2.0);
	vec2 ic = vec2(bl - br, bt - bb) / 2.0;
	vec4 ir = max(vec4(0), r - vec4(max(bt, bl), max(bt, br), max(bb, br), max(bb, bl)));
	float di = sdBox(l - ic, ih, ir, corner);
	float bm = cov * clamp01(0.5 + di / aa);
	if (bm <= 0) return col;
	float ds[4] = float[4](bt <= 0 ? -1e9 : ((ic.y - ih.y) - l.y) / bt, br <= 0 ? -1e9 : (l.x - (ic.x + ih.x)) / br,
		bb <= 0 ? -1e9 : (l.y - (ic.y + ih.y)) / bb, bl <= 0 ? -1e9 : ((ic.x - ih.x) - l.x) / bl);
	int side = 0;
	for (int i = 1; i < 4; i++) if (ds[i] > ds[side]) side = i;
	vec4 bc = V(I, 28 + min(side, int(V(I, 24).y) - 1)) * bm;
	return bc + col * (1.0 - bc.a);
}

float blendOne(int mode, float cs, float cb) {
	if (mode == 1) return cs * cb;
	if (mode == 2) return cs + cb - cs * cb;
	if (mode == 4) return min(cs, cb);
	if (mode == 5) return max(cs, cb);
	if (mode == 6) return cb <= 0 ? 0.0 : (cs >= 1 ? 1.0 : min(1.0, cb / (1.0 - cs)));
	if (mode == 7) return cb >= 1 ? 1.0 : (cs <= 0 ? 0.0 : 1.0 - min(1.0, (1.0 - cb) / cs));
	if (mode == 9) {
		if (cs <= 0.5) return cb - (1.0 - 2.0 * cs) * cb * (1.0 - cb);
		float d = cb <= 0.25 ? ((16.0 * cb - 12.0) * cb + 4.0) * cb : sqrt(cb);
		return cb + (2.0 * cs - 1.0) * (d - cb);
	}
	if (mode == 10) return abs(cs - cb);
	if (mode == 11) return cs + cb - 2.0 * cs * cb;
	return cs;
}

float hardLight(float cs, float cb) { return cs <= 0.5 ? cb * 2.0 * cs : (2.0 * cs - 1.0) + cb - (2.0 * cs - 1.0) * cb; }

float blendCh(int mode, float cs, float cb) {
	if (mode == 3) return hardLight(cb, cs);
	if (mode == 8) return hardLight(cs, cb);
	return blendOne(mode, cs, cb);
}

vec4 blendPix(int mode, vec4 s, vec4 d) {
	if (mode == 0) return s + d * (1.0 - s.a);
	if (mode == 12) return min(s + d, vec4(1));
	if (s.a <= 0) return d;
	vec3 us = s.rgb / s.a, ud = d.a > 0 ? d.rgb / d.a : vec3(0);
	vec3 b = vec3(blendCh(mode, us.r, ud.r), blendCh(mode, us.g, ud.g), blendCh(mode, us.b, ud.b));
	return vec4((1.0 - d.a) * s.rgb + (1.0 - s.a) * d.rgb + s.a * d.a * b, s.a + d.a * (1.0 - s.a));
}

// paintAt and paintHalf are where pt is in the box the fill spans, and
// its half size: the primitive's own (l, h), or its paint box (v[39]).
vec2 paintAt(uint I, vec2 pt, vec2 l) {
	vec4 b = V(I, 39);
	if (b.z <= 0.0) return l;
	return toLocal(pt - (b.xy + b.zw / 2.0), mat(V(I, 6)));
}

vec2 paintHalf(uint I, vec2 h) {
	vec4 b = V(I, 39);
	return b.z > 0.0 ? b.zw / 2.0 : h;
}

// clipsAt returns how much of the pixel at pt the primitive's clips
// cover (shade.gl's shade, its clips).
float clipsAt(uint I, vec2 pt, float aa) {
	float cov = 1.0;
	if (V(I, 0).w > 0.5) {
		vec4 cl = V(I, 4);
		vec2 ch = cl.zw / 2.0;
		vec2 q = toLocal(pt - (cl.xy + ch), mat(V(I, 7)));
		cov = clamp01(0.5 - sdBox(q, ch, cornerRadii(V(I, 5), ch), 0) / aa);
	}
	if (V(I, 0).w > 1.5) {
		vec4 cl = V(I, 36);
		vec2 ch = cl.zw / 2.0;
		vec2 q = toLocal(pt - (cl.xy + ch), mat(V(I, 38)));
		cov *= clamp01(0.5 - sdBox(q, ch, cornerRadii(V(I, 37), ch), 0) / aa);
	}
	return cov;
}

vec4 applyMatrix(vec4 c) {
	vec4 u = c.a > 0 ? vec4(c.rgb / c.a, c.a) : vec4(0);
	float r = clamp01(pc.m[0] * u.r + pc.m[1] * u.g + pc.m[2] * u.b + pc.m[3] * u.a + pc.m[4]);
	float g = clamp01(pc.m[5] * u.r + pc.m[6] * u.g + pc.m[7] * u.b + pc.m[8] * u.a + pc.m[9]);
	float b = clamp01(pc.m[10] * u.r + pc.m[11] * u.g + pc.m[12] * u.b + pc.m[13] * u.a + pc.m[14]);
	float a = clamp01(pc.m[15] * u.r + pc.m[16] * u.g + pc.m[17] * u.b + pc.m[18] * u.a + pc.m[19]);
	return vec4(vec3(r, g, b) * a, a);
}

// maskAt: how much of the pixel a group's box (if shaped) and mask, and
// its clip, cover.
float maskAt(uint I, vec2 pt, float aa, float t) {
	float cov = clipsAt(I, pt, aa);
	bool backdrop = V(I, 10).w > 2.5;
	if (V(I, 10).z > 0.5 || backdrop) {
		vec4 rect = V(I, 1);
		vec2 h = rect.zw / 2.0;
		vec2 l = toLocal(pt - (rect.xy + h), mat(V(I, 6)));
		bool paint = V(I, 12).x > 0.5;
		if (backdrop || !paint) cov *= clamp01(0.5 - sdBox(l, h, cornerRadii(V(I, 2), h), int(V(I, 0).y)) / aa);
		if (!backdrop && paint) cov *= shadePaint(I, 12, l, h, t).a;
	}
	return cov;
}


// dstAt is the target under the fragment: its copy's (SPECIAL), read
// before the primitive.
vec4 dstAt() {
#ifdef SPECIAL
	return texelFetch(src, ivec2(gl_FragCoord.xy) + ivec2(pc.offs.zw), 0);
#else
	return vec4(0.0);
#endif
}

// result: what the primitive leaves: blended with the target's copy for
// the blend modes that read it (SPECIAL), otherwise its premultiplied
// color for the pipeline's blending (over, or plus for mode 12).
vec4 result(int mode, vec4 col) {
#ifdef SPECIAL
	return blendPix(mode, col, dstAt());
#else
	return col;
#endif
}

#ifdef FMAIN
void main() {
	uint I = vinst * 40u;
	outColor = result(int(V(I, 8).w), vec4(0.0));
	vec2 pt = vpt;
	float aa = 1.0 / pc.scale;
	int kind = int(V(I, 0).x), corner = int(V(I, 0).y), bstyle = int(V(I, 0).z);
	float clipCov = clipsAt(I, pt, aa);
	if (clipCov <= 0.0) return;
	vec4 rect = V(I, 1);
	vec2 h = rect.zw / 2.0;
	vec2 l = toLocal(pt - (rect.xy + h), mat(V(I, 6)));
	vec4 r = cornerRadii(V(I, 2), h);
	float border = V(I, 8).x, blur = V(I, 8).y, opacity = V(I, 8).z;
	int blend = int(V(I, 8).w);
	vec4 col = vec4(0.0);
	if (kind == 0) {
		float d = sdBox(l, h, r, corner);
		float cov = clamp01(0.5 - d / aa);
		col = shadePaint(I, 12, paintAt(I, pt, l), paintHalf(I, h), pc.time) * cov;
		if (V(I, 10).x > 0.5) {
			col = sideBorders(I, col, l, h, r, cov, aa, corner);
		} else if (border > 0.0 && V(I, 24).x > 0.5) {
			float bm;
			if (bstyle == 2) {
				bm = borderMask(2, d, perimPos(l, h, r), perimeterOf(h, r), border, aa);
			} else {
				bm = cov * clamp01(0.5 + (d + border) / aa);
				if (bstyle != 0) bm *= borderMask(bstyle, d, perimPos(l, h, r), perimeterOf(h, r), border, aa);
			}
			if (bm > 0.0) {
				vec4 bc = shadePaint(I, 24, l, h, pc.time) * bm;
				col = bc + col * (1.0 - bc.a);
			}
		}
	} else if (kind == 1) {
		float sigma = blur / 2.0, a;
		if (sigma < 0.25) a = clamp01(0.5 - sdBox(l, h, r, corner) / aa);
		else a = clamp01(shadowAt(l, h, quadRadius(l, r), sigma));
		col = V(I, 16) * a;
	} else if (kind == 2) {
		float sigma = blur / 2.0, a;
		if (h.x <= 0.0 || h.y <= 0.0) a = 1.0;
		else if (sigma < 0.25) a = 1.0 - clamp01(0.5 - sdBox(l, h, r, 0) / aa);
		else a = 1.0 - clamp01(shadowAt(l, h, quadRadius(l, r), sigma));
		col = V(I, 16) * a;
	} else {
		vec2 f = (l + h) / max(rect.zw, vec2(1e-6));
		vec4 uv = V(I, 11);
		vec2 at = uv.xy + f * (uv.zw - uv.xy);
		if (V(I, 10).y > 0.5) col = texture(colors, at) * V(I, 16).a;
		else if (V(I, 39).z > 0.0) col = shadePaint(I, 12, paintAt(I, pt, l), paintHalf(I, h), pc.time) * texture(atlas, at).r;
		else col = V(I, 16) * texture(atlas, at).r;
	}
	col *= clipCov * opacity;
	outColor = result(blend, col);
}
#endif

#ifdef FCOMPOSITE
void main() {
	uint I = vinst * 40u;
	ivec2 px = ivec2(gl_FragCoord.xy) + ivec2(pc.offs.xy);
	ivec2 size = textureSize(src, 0);
	vec4 col;
	if (pc.params.y > 0.5) {
		ivec2 at = px - ivec2(pc.params.zw);
		float a = (at.x < 0 || at.y < 0 || at.x >= size.x || at.y >= size.y) ? 0.0 : texelFetch(src, at, 0).a;
		col = pc.shadow * a;
	} else {
		col = texelFetch(src, px, 0);
		if (pc.params.x > 0.5) col = applyMatrix(col);
		col *= maskAt(I, vpt, 1.0 / pc.scale, pc.time);
	}
	col *= V(I, 8).z;
	outColor = col; // over (or plus): the pipeline's blending
}
#endif

#ifdef FBACKDROP
void main() {
	uint I = vinst * 40u;
	vec4 col = texelFetch(src, ivec2(gl_FragCoord.xy) + ivec2(pc.offs.xy), 0);
	if (pc.params.x > 0.5) col = applyMatrix(col);
	float cov = maskAt(I, vpt, 1.0 / pc.scale, pc.time);
	outColor = col * cov; // over the target
}
#endif

#ifdef FBLUR
void main() {
	vec2 size = vec2(textureSize(src, 0));
	vec2 p = gl_FragCoord.xy + pc.offs.xy;
	float radius = pc.params.w, sigma = pc.params.z;
	vec2 dir = pc.params.xy;
	if (radius <= 0.0) { outColor = texelFetch(src, ivec2(p), 0); return; }
	// Large blurs are smooth: taps a step apart (r / 12), at most 25.
	float st = max(1.0, radius / 12.0);
	int n = int(ceil(radius / st));
	vec4 acc = vec4(0.0);
	float ws = 0.0;
	for (int k = -n; k <= n; k++) {
		float o = float(k) * st;
		float w = exp(-o * o / (2.0 * sigma * sigma));
		acc += texture(src, (p + dir * o) / size) * w;
		ws += w;
	}
	outColor = acc / ws;
}
#endif
#endif
