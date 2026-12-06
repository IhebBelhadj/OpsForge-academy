import { BaseEdge, EdgeLabelRenderer, type EdgeProps, getStraightPath } from "@xyflow/react";

import { cn } from "@/lib/utils";

import type { WanEdge as WanEdgeType } from "./layout";

const stroke = { ok: "var(--spark)", changed: "var(--amber)", cut: "var(--red)" } as const;

/** A WAN link on the lab map: spark when it is as configured, amber when changed live, red and dashed when cut, with
 * its round-trip time (or "cut") on a pill at the middle. */
export function WanEdge({ id, sourceX, sourceY, targetX, targetY, data }: EdgeProps<WanEdgeType>) {
  const [path, labelX, labelY] = getStraightPath({ sourceX, sourceY, targetX, targetY });
  const condition = data?.condition ?? "ok";
  return (
    <>
      <BaseEdge
        id={id}
        path={path}
        style={{
          stroke: stroke[condition],
          strokeWidth: 4,
          strokeLinecap: "round",
          strokeDasharray: condition === "cut" ? "4 10" : undefined,
        }}
      />
      <EdgeLabelRenderer>
        <span
          className={cn(
            "nodrag nopan absolute rounded-full border bg-paper px-2.5 py-0.5 text-xs font-semibold",
            condition === "cut" ? "border-red text-red" : "border-rule text-ink",
          )}
          style={{ transform: `translate(-50%, -50%) translate(${String(labelX)}px, ${String(labelY)}px)` }}
        >
          {condition === "cut" ? "cut" : data?.rtt}
        </span>
      </EdgeLabelRenderer>
    </>
  );
}
