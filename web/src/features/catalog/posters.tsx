/* Course posters (design.md §1): one 320×180 scene per course, drawn from what the course is about and from its
 * climax, on the dark band in both themes. Wordless (the card's heading names the course) except where the type is
 * the picture. The logo's colours keep their meaning: cyan works, crimson breaks, the pale spark is what is new. */

const SPARK = "#21aed5";
const SPARK_LIGHT = "#4fc3e3";
const SPARK_DEEP = "#178aaa";
const CRIMSON = "#d5214b";
const PINK = "#e44e71";
const PALE = "#f6cfff";
const LINE = "#2c4c6e";

type Point = readonly [number, number];
const pts = (ps: readonly Point[]) => ps.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(" ");

// ---- Kubernetes: one cluster over three regions, region c lost and its pods placed again on a and b ----

const K = 1;
/** Isometric projection of a point on the lab floor (x, y) at height z. */
function iso(x: number, y: number, z: number): Point {
  return [160 + (x - y) * 0.866 * K, 62 + (x + y) * 0.5 * K - z * K];
}

interface BoxColours {
  top: string;
  left: string;
  right: string;
  stroke?: string;
  dash?: string;
}

/** A box's three visible faces: top, front-left (+y) and front-right (+x). */
function Box({
  x,
  y,
  z,
  w,
  d,
  h,
  c,
}: {
  x: number;
  y: number;
  z: number;
  w: number;
  d: number;
  h: number;
  c: BoxColours;
}) {
  const stroke = c.stroke
    ? { stroke: c.stroke, strokeWidth: 1, strokeDasharray: c.dash, strokeLinejoin: "round" as const }
    : {};
  return (
    <g {...stroke}>
      <polygon
        points={pts([iso(x, y + d, z + h), iso(x + w, y + d, z + h), iso(x + w, y + d, z), iso(x, y + d, z)])}
        fill={c.left}
      />
      <polygon
        points={pts([iso(x + w, y, z + h), iso(x + w, y + d, z + h), iso(x + w, y + d, z), iso(x + w, y, z)])}
        fill={c.right}
      />
      <polygon
        points={pts([iso(x, y, z + h), iso(x + w, y, z + h), iso(x + w, y + d, z + h), iso(x, y + d, z + h)])}
        fill={c.top}
      />
    </g>
  );
}

const SLAB = 64;
const SLAB_H = 9;
const POD = 14;
const SLOTS: Point[] = [
  [12, 12],
  [38, 12],
  [12, 38],
  [38, 38],
];
const slab: BoxColours = { top: "#1c3552", left: "#132840", right: "#0e2034", stroke: LINE };
const lost: BoxColours = { top: "#2a0d1c", left: "#220a17", right: "#1a0812", stroke: CRIMSON, dash: "3 3" };
const pod: BoxColours = { top: SPARK_LIGHT, left: SPARK, right: SPARK_DEEP };
const placedAgain: BoxColours = { top: PALE, left: SPARK_LIGHT, right: SPARK };

function Region({ x, y, pods, down }: { x: number; y: number; pods: BoxColours[]; down?: boolean }) {
  return (
    <g>
      <Box x={x} y={y} z={0} w={SLAB} d={SLAB} h={SLAB_H} c={down ? lost : slab} />
      {down
        ? SLOTS.slice(0, 3).map(([sx, sy]) => (
            <polygon
              key={`${String(sx)}-${String(sy)}`}
              points={pts([
                iso(x + sx, y + sy, SLAB_H),
                iso(x + sx + POD, y + sy, SLAB_H),
                iso(x + sx + POD, y + sy + POD, SLAB_H),
                iso(x + sx, y + sy + POD, SLAB_H),
              ])}
              fill="none"
              stroke={PINK}
              strokeDasharray="2 2"
            />
          ))
        : pods.map((c, i) => {
            const [sx, sy] = SLOTS[i] ?? [0, 0];
            return (
              <Box key={`${String(sx)}-${String(sy)}`} x={x + sx} y={y + sy} z={SLAB_H} w={POD} d={POD} h={POD} c={c} />
            );
          })}
    </g>
  );
}

function ClusterPoster() {
  // the floor's grid, then the regions back to front (painter's order: x + y)
  const grid = [-20, 10, 40, 70, 100, 130, 160];
  return (
    <>
      <g stroke={SPARK} strokeOpacity={0.09} strokeWidth={1}>
        {grid.map((g) => (
          <line
            key={`x${String(g)}`}
            x1={iso(g, -40, 0)[0]}
            y1={iso(g, -40, 0)[1]}
            x2={iso(g, 190, 0)[0]}
            y2={iso(g, 190, 0)[1]}
          />
        ))}
        {grid.map((g) => (
          <line
            key={`y${String(g)}`}
            x1={iso(-40, g, 0)[0]}
            y1={iso(-40, g, 0)[1]}
            x2={iso(190, g, 0)[0]}
            y2={iso(190, g, 0)[1]}
          />
        ))}
      </g>
      <Region x={0} y={0} pods={[pod, pod, pod, placedAgain]} />
      <Region x={88} y={0} pods={[pod, placedAgain, pod, placedAgain]} />
      <Region x={0} y={88} pods={[]} down />
    </>
  );
}

// ---- Cloud networking: three sites on the planet's curve, the direct link cut, traffic on the detour ----

const PLANET: Point = [160, 560];
const R = 440;
/** The point of the planet's rim above x. */
function rim(x: number): Point {
  const dx = x - PLANET[0];
  return [x, PLANET[1] - Math.sqrt(R * R - dx * dx)];
}
/** A point along the quadratic curve a → b bent through control c. */
function along(a: Point, c: Point, b: Point, t: number): Point {
  const u = 1 - t;
  return [u * u * a[0] + 2 * u * t * c[0] + t * t * b[0], u * u * a[1] + 2 * u * t * c[1] + t * t * b[1]];
}
const quad = (a: Point, c: Point, b: Point) =>
  `M${a[0].toFixed(1)} ${a[1].toFixed(1)}Q${c[0].toFixed(1)} ${c[1].toFixed(1)} ${b[0].toFixed(1)} ${b[1].toFixed(1)}`;

function NetworkPoster() {
  const a = rim(62);
  const b = rim(172);
  const c = rim(268);
  const direct: Point = [165, -8];
  const ab: Point = [112, 52];
  const bc: Point = [222, 56];
  const cut = along(a, direct, c, 0.5);
  const stars: Point[] = [
    [24, 22],
    [58, 70],
    [102, 18],
    [214, 14],
    [252, 64],
    [296, 30],
    [140, 92],
    [300, 96],
  ];
  return (
    <>
      {stars.map(([x, y]) => (
        <circle key={`${String(x)}-${String(y)}`} cx={x} cy={y} r={0.9} fill={PALE} opacity={0.45} />
      ))}
      <circle cx={PLANET[0]} cy={PLANET[1]} r={R} fill="#10243a" stroke={LINE} strokeWidth={1.5} />
      {[16, 34, 56].map((d) => (
        <circle
          key={d}
          cx={PLANET[0]}
          cy={PLANET[1]}
          r={R - d}
          fill="none"
          stroke={SPARK}
          strokeOpacity={0.14}
          strokeDasharray="1 5"
        />
      ))}
      {/* ping ripples from site a */}
      {[11, 19, 27].map((r, i) => (
        <path
          key={r}
          d={`M${String(a[0] - r)} ${a[1].toFixed(1)}A${String(r)} ${String(r)} 0 0 1 ${String(a[0] + r)} ${a[1].toFixed(1)}`}
          fill="none"
          stroke={SPARK_LIGHT}
          strokeOpacity={0.55 - i * 0.15}
        />
      ))}
      {/* the direct link, cut in the middle */}
      <path
        d={quad(a, direct, c)}
        fill="none"
        stroke={CRIMSON}
        strokeWidth={2}
        strokeDasharray="44 12 44"
        pathLength={100}
        strokeLinecap="round"
      />
      <path
        d={`M${String(cut[0] - 5)} ${String(cut[1] - 5)}l10 10m0 -10l-10 10`}
        stroke={PINK}
        strokeWidth={2}
        strokeLinecap="round"
      />
      {/* the detour the routers found, with packets on it */}
      <path d={quad(a, ab, b)} fill="none" stroke={SPARK} strokeWidth={2.5} strokeLinecap="round" />
      <path d={quad(b, bc, c)} fill="none" stroke={SPARK} strokeWidth={2.5} strokeLinecap="round" />
      {[along(a, ab, b, 0.35), along(a, ab, b, 0.7), along(b, bc, c, 0.4)].map(([x, y]) => (
        <circle key={x} cx={x} cy={y} r={2.4} fill={PALE} />
      ))}
      {[a, b, c].map(([x, y]) => (
        <g key={x}>
          <circle cx={x} cy={y} r={6.5} fill="#10243a" stroke={SPARK_LIGHT} strokeWidth={1.5} />
          <circle cx={x} cy={y} r={2.5} fill={PALE} />
        </g>
      ))}
    </>
  );
}

// ---- Data structures and algorithms: brackets matched as a stack matches them, the last one wrong ----

function BracketsPoster() {
  const glyphs: { ch: string; fill: string }[] = [
    { ch: "{", fill: SPARK },
    { ch: "[", fill: SPARK_LIGHT },
    { ch: "(", fill: PALE },
    { ch: ")", fill: PALE },
    { ch: "]", fill: SPARK_LIGHT },
    { ch: ")", fill: PINK },
  ];
  const x = (i: number) => 160 + (i - 2.5) * 36;
  const baseline = 112;
  // pairs as a stack closes them: innermost first; the last closer does not match its opener
  const pairs: { from: number; to: number; depth: number; ok: boolean }[] = [
    { from: 2, to: 3, depth: 12, ok: true },
    { from: 1, to: 4, depth: 22, ok: true },
    { from: 0, to: 5, depth: 32, ok: false },
  ];
  const bars = Array.from({ length: 12 }, (_, i) => 18 + i * 10);
  return (
    <>
      {bars.map((h, i) => (
        <rect key={h} x={14 + i * 25} y={180 - h} width={17} height={h} fill="#13294a" opacity={0.85} />
      ))}
      {glyphs.map((g, i) => (
        <text
          key={`${g.ch}${String(i)}`}
          x={x(i)}
          y={baseline}
          textAnchor="middle"
          fill={g.fill}
          fontSize={82}
          fontWeight={700}
          style={{ fontFamily: "var(--font-display)" }}
        >
          {g.ch}
        </text>
      ))}
      {pairs.map((p) => (
        <path
          key={p.from}
          d={`M${String(x(p.from))} 128Q${String((x(p.from) + x(p.to)) / 2)} ${String(128 + p.depth * 1.6)} ${String(x(p.to))} 128`}
          fill="none"
          stroke={p.ok ? SPARK_LIGHT : CRIMSON}
          strokeWidth={2}
          strokeDasharray={p.ok ? undefined : "4 4"}
          strokeLinecap="round"
        />
      ))}
    </>
  );
}

/** The posters by course id: a course without one keeps the logo's rays (course-cover.tsx). */
export const posters: Record<string, { name: string; Scene: () => React.ReactNode }> = {
  "kubernetes-fundamentals": { name: "cluster", Scene: ClusterPoster },
  "cloud-networking-basics": { name: "network", Scene: NetworkPoster },
  algorithms: { name: "brackets", Scene: BracketsPoster },
};
