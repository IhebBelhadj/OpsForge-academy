import { cn } from "@/lib/utils";

import { posters } from "./posters";

const W = 320;
const H = 180;
/** FNV-1a of a course id: the seed of its cover. */
function hash(id: string): number {
  let h = 0x811c9dc5;
  for (let i = 0; i < id.length; i++) {
    h ^= id.charCodeAt(i);
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return h;
}

/** Where a course's rays meet (x in a 320×180 cover), from its id: FNV-1a, so the same course always looks the same
 * and courses look different, between 96 and 224 so both ray families keep room. */
export function focus(id: string): number {
  return 96 + (hash(id) % 129);
}

/** How high a course's rays meet (y in the cover, the logo's foot being the lowest), from other bits of the same
 * hash: between 104 and 160. */
export function rise(id: string): number {
  return 104 + ((hash(id) >>> 12) % 57);
}

/** One ray: a thin triangle from an edge toward the meeting point, stopping `gap` short of it (the logo's outer
 * rays point at the V's foot without touching it). */
function ray(baseX: number, baseY: number, width: number, fx: number, fy: number, gap: number) {
  const dx = fx - baseX;
  const dy = fy - baseY;
  const len = Math.hypot(dx, dy);
  const tipX = fx - (dx / len) * gap;
  const tipY = fy - (dy / len) * gap;
  // the base runs across the ray's direction
  const nx = (-dy / len) * (width / 2);
  const ny = (dx / len) * (width / 2);
  const p = (x: number, y: number) => `${x.toFixed(1)},${y.toFixed(1)}`;
  return `${p(baseX + nx, baseY + ny)} ${p(baseX - nx, baseY - ny)} ${p(tipX, tipY)}`;
}

const rows = [
  { y: -10, width: 34, gap: 24 },
  { y: 40, width: 22, gap: 30 },
  { y: 88, width: 16, gap: 36 },
  { y: 128, width: 10, gap: 42 },
];

/** The logo's rays drawn again for a course: crimson from the left (what breaks), cyan from the right (what works),
 * meeting at a point of its own with the logo's pale spark between them. */
function Rays({ id }: { id: string }) {
  const fx = focus(id);
  const fy = rise(id);
  return (
    <>
      {rows.map((r, i) => (
        <polygon
          key={`l${String(r.y)}`}
          points={ray(0, r.y * (fy / 150), r.width, fx, fy, r.gap)}
          fill={i % 2 ? "#e44e71" : "#d5214b"}
        />
      ))}
      {rows.map((r, i) => (
        <polygon
          key={`r${String(r.y)}`}
          points={ray(W, r.y * (fy / 150), r.width, fx, fy, r.gap)}
          fill={i % 2 ? "#4fc3e3" : "#21aed5"}
        />
      ))}
      <path fill="#f6cfff" d={`M${String(fx)} ${String(fy - 12)}l-7 14h14z`} />
    </>
  );
}

/** A course's cover (design.md §1): its poster (posters.tsx), a scene of what the course is about, or the logo's rays
 * for a course without one. Decorative: the card's heading names the course. */
export function CourseCover({ id, className }: { id: string; className?: string }) {
  const poster = posters[id];
  return (
    <div data-poster={poster?.name ?? "rays"} className={cn("relative overflow-hidden bg-band", className)}>
      <svg viewBox={`0 0 ${String(W)} ${String(H)}`} className="block h-auto w-full" aria-hidden focusable="false">
        {poster ? <poster.Scene /> : <Rays id={id} />}
      </svg>
    </div>
  );
}
