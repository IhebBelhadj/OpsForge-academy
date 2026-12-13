import { type Edge, type Node, Position } from "@xyflow/react";

import type { LabState } from "@/api/client";

export type Condition = LabState["links"][string]["condition"];
export interface SiteData extends Record<string, unknown> {
  site: string;
  machines: { name: string; status: string }[];
}
export interface WanData extends Record<string, unknown> {
  condition: Condition;
  rtt: string;
}
export type SiteNode = Node<SiteData, "site">;
export type WanEdge = Edge<WanData, "wan">;
type Side = "top" | "right" | "bottom" | "left";

const WIDTH = 160;

/** "40ms" → "40 ms". */
export function ms(rtt: string) {
  return rtt.replace(/^(\d+(?:\.\d+)?)(ms|s)$/, "$1 $2");
}

/** Where each site's centre goes on a 600×340 board: the lab's three regions as a triangle (as the Phase 10 signal
 * box drew them), any other count on a circle. */
function centres(ids: string[]): Record<string, { x: number; y: number }> {
  if (ids.length === 3) {
    const [a = "", b = "", c = ""] = ids;
    return { [a]: { x: 110, y: 80 }, [b]: { x: 490, y: 80 }, [c]: { x: 300, y: 250 } };
  }
  return Object.fromEntries(
    ids.map((id, i) => {
      const t = (2 * Math.PI * i) / Math.max(ids.length, 1) - Math.PI / 2;
      return [id, { x: 300 + 200 * Math.cos(t), y: 170 + 110 * Math.sin(t) }];
    }),
  );
}

/** The side of a box at `from` that faces `to`: a side only when the other box is mostly beside it (the boxes are
 * wide and short, so a diagonal neighbour is better reached from the top or bottom). */
function facing(from: { x: number; y: number }, to: { x: number; y: number }): Side {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  if (Math.abs(dx) > 2 * Math.abs(dy)) return dx >= 0 ? "right" : "left";
  return dy >= 0 ? "bottom" : "top";
}

const positionOf = { top: Position.Top, right: Position.Right, bottom: Position.Bottom, left: Position.Left } as const;

/** A box's handles, one source and one target at the middle of each side (site-node.tsx renders the same ids), given
 * up front so React Flow draws edges without measuring the boxes first. */
function handles(height: number): NonNullable<SiteNode["handles"]> {
  const at: Record<Side, { x: number; y: number }> = {
    top: { x: WIDTH / 2, y: 0 },
    right: { x: WIDTH, y: height / 2 },
    bottom: { x: WIDTH / 2, y: height },
    left: { x: 0, y: height / 2 },
  };
  return (Object.keys(at) as Side[]).flatMap((side) =>
    (["source", "target"] as const).map((type) => ({
      id: side,
      type,
      position: positionOf[side],
      x: at[side].x,
      y: at[side].y,
      width: 1,
      height: 1,
    })),
  );
}

/** The lab's sites as React Flow nodes (each sized for its machines, gateways left out: the box is the gateway) and
 * its WAN links as edges between the sides that face each other. A link naming a site the lab does not have is
 * skipped. Sizes are given, so edges draw without measuring (and in tests). */
export function layout(state: LabState): { nodes: SiteNode[]; edges: WanEdge[] } {
  const ids = Object.keys(state.sites).sort();
  const at = centres(ids);
  const nodes = ids.map((id): SiteNode => {
    const machines = state.nodes
      .filter((n) => n.site === id && n.role !== "gateway")
      .map((n) => ({ name: n.name, status: n.status }));
    const height = 40 + 18 * Math.max(machines.length, 1);
    const c = at[id] ?? { x: 0, y: 0 };
    return {
      id,
      type: "site",
      position: { x: c.x - WIDTH / 2, y: c.y - height / 2 },
      width: WIDTH,
      height,
      handles: handles(height),
      data: { site: id, machines },
    };
  });
  const edges = Object.entries(state.links)
    .sort(([a], [b]) => a.localeCompare(b))
    .flatMap(([id, link]): WanEdge[] => {
      const [source = "", target = ""] = id.split("-");
      const a = at[source];
      const b = at[target];
      if (!a || !b) return [];
      return [
        {
          id,
          source,
          target,
          sourceHandle: facing(a, b),
          targetHandle: facing(b, a),
          type: "wan",
          data: { condition: link.condition, rtt: ms(link.live.rtt) },
        },
      ];
    });
  return { nodes, edges };
}
