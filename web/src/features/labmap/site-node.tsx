import { Handle, type NodeProps, Position } from "@xyflow/react";

import { cn } from "@/lib/utils";

import type { SiteNode as SiteNodeType } from "./layout";

const sides = [
  ["top", Position.Top],
  ["right", Position.Right],
  ["bottom", Position.Bottom],
  ["left", Position.Left],
] as const;

/** A region on the lab map: its gateway is the box itself, the other machines are listed inside with a lamp each.
 * A machine that is not running turns the box's border red (broken). One hidden handle of each kind per side, so a
 * link leaves from the side that faces the other region (layout.ts). */
export function SiteNode({ data }: NodeProps<SiteNodeType>) {
  const down = data.machines.some((m) => m.status !== "Running");
  return (
    <div
      className={cn(
        "h-full w-full rounded-md border bg-surface px-3 py-2 text-left",
        down ? "border-2 border-red" : "border-rule",
      )}
    >
      <p className="font-display text-sm leading-tight font-semibold text-ink">Region {data.site}</p>
      <ul className="mt-1.5 space-y-0.5">
        {data.machines.map((m) => (
          <li key={m.name} className="flex items-center gap-2 font-mono text-[11px] text-ink-soft">
            <span
              aria-hidden
              className={cn("size-2 shrink-0 rounded-full", m.status === "Running" ? "bg-green" : "bg-red")}
            />
            {m.name}
            {m.status === "Running" ? "" : ` (${m.status})`}
          </li>
        ))}
      </ul>
      {sides.map(([id, position]) => (
        <span key={id}>
          <Handle id={id} type="source" position={position} isConnectable={false} className="!opacity-0" />
          <Handle id={id} type="target" position={position} isConnectable={false} className="!opacity-0" />
        </span>
      ))}
    </div>
  );
}
