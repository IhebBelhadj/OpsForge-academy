import type { LabState } from "@/api/client";

/** Whether the lab differs from its topology: a link changed or cut, a fault in place, a node not running. */
export function labChanged(state: LabState) {
  return (
    state.fault ||
    Object.values(state.links).some((l) => l.condition !== "ok") ||
    state.nodes.some((n) => n.status !== "Running")
  );
}
