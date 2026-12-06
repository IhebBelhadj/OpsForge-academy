import { useQuery } from "@tanstack/react-query";
import type { EdgeTypes, NodeTypes } from "@xyflow/react";
import { useMemo } from "react";

import { type LabState, queries } from "@/api/client";
import { Flow } from "@/components/flow";
import { Skeleton } from "@/components/ui/skeleton";

import { layout, ms } from "./layout";
import { SiteNode } from "./site-node";
import { WanEdge } from "./wan-edge";

const linkName = { ok: "as configured", changed: "changed live", cut: "cut" } as const;
const nodeTypes: NodeTypes = { site: SiteNode };
const edgeTypes: EdgeTypes = { wan: WanEdge };

/** The mimic panel (design.md): the lab's regions and the WAN links between them, drawn with React Flow as every graph
 * on the site is. Gateways are the region boxes themselves; the other machines are listed inside. A list under the
 * drawing says the same for screen readers; the legend says what the colours mean. */
export function LabMap({ state, className }: { state: LabState; className?: string | undefined }) {
  const { nodes, edges } = useMemo(() => layout(state), [state]);
  const links = Object.entries(state.links).sort(([a], [b]) => a.localeCompare(b));
  return (
    <Flow nodes={nodes} edges={edges} nodeTypes={nodeTypes} edgeTypes={edgeTypes} label="Lab map" className={className}>
      <ul aria-label="Links" className="sr-only">
        {links.map(([id, l]) => (
          <li key={id}>{`${id}: ${linkName[l.condition]}, ${ms(l.live.rtt)}`}</li>
        ))}
      </ul>
      <figcaption className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-sm text-ink-soft">
        <span className="flex items-center gap-2">
          <span aria-hidden className="h-1 w-6 rounded-full bg-spark" /> As configured
        </span>
        <span className="flex items-center gap-2">
          <span aria-hidden className="h-1 w-6 rounded-full bg-amber" /> Changed live
        </span>
        <span className="flex items-center gap-2">
          <span aria-hidden className="w-6 border-t-4 border-dotted border-red" /> Cut
        </span>
        <span className="flex items-center gap-2">
          <span aria-hidden className="size-2.5 rounded-full bg-green" /> Machine running
        </span>
      </figcaption>
    </Flow>
  );
}

/** The lab map of the lab as it is now (GET /lab/state, refreshed while shown). */
export function LiveLabMap({ className }: { className?: string | undefined }) {
  const state = useQuery({ ...queries.labState(), refetchInterval: 10_000 });
  if (state.isPending) return <Skeleton aria-label="Loading the lab map" className="aspect-[600/340] w-full" />;
  if (state.isError)
    return <p className="text-sm text-ink-soft">The lab map is not available: {state.error.message}</p>;
  if (!state.data.up)
    return (
      <p className="text-sm text-ink-soft">
        The lab is down{state.data.error ? `: ${state.data.error}` : ""}. Start it on the lab host, then come back.
      </p>
    );
  return <LabMap state={state.data} className={className} />;
}
