import { describe, expect, it } from "vitest";

import type { LabState } from "@/api/client";
import { labStateFixture } from "@/test/server";

import { layout } from "./layout";

type Link = LabState["links"][string];
const ok = (rtt: string): Link => ({ condition: "ok", live: { rtt }, desired: { rtt } });
const cut = (): Link => ({ condition: "cut", live: { rtt: "1ms", loss: "100%" }, desired: { rtt: "1ms" } });

/** The fixture's lab with other sites and links. */
function state(sites: string[], links: Record<string, Link>): LabState {
  return {
    ...labStateFixture,
    sites: Object.fromEntries(sites.map((s) => [s, { public_ip: "198.51.100.9", vpc: "10.0.0.0/24" }])),
    links,
    nodes: [],
  };
}

describe("the lab map's layout", () => {
  it("places the three regions, draws their links between facing sides, and skips a link to no site", () => {
    const { nodes, edges } = layout(state(["a", "b", "c"], { "a-b": ok("40ms"), "b-c": cut(), "a-x": ok("1ms") }));
    expect(nodes.map((n) => n.id)).toEqual(["a", "b", "c"]);
    expect(edges.map((e) => e.id)).toEqual(["a-b", "b-c"]);
    expect(edges[0]).toMatchObject({
      source: "a",
      target: "b",
      sourceHandle: "right",
      targetHandle: "left",
      type: "wan",
      data: { condition: "ok", rtt: "40 ms" },
    });
    expect(edges[1]).toMatchObject({ data: { condition: "cut" } });
  });

  it("joins a region below another by its top, not its side", () => {
    const { edges } = layout(state(["a", "b", "c"], { "a-c": ok("1ms"), "b-c": ok("1ms") }));
    expect(edges.map((e) => [e.sourceHandle, e.targetHandle])).toEqual([
      ["bottom", "top"],
      ["bottom", "top"],
    ]);
  });

  it("sizes each site for its machines, the gateway left out", () => {
    const { nodes } = layout(labStateFixture);
    const a = nodes.find((n) => n.id === "a");
    expect(a?.data.machines).toEqual([{ name: "a-cp1", status: "Running" }]);
    expect(a).toMatchObject({ type: "site", width: 160, height: 58 });
  });

  it("puts any other number of sites on a circle", () => {
    const { nodes } = layout(state(["a", "b", "c", "d", "e"], {}));
    expect(nodes).toHaveLength(5);
    expect(new Set(nodes.map((n) => `${String(n.position.x)},${String(n.position.y)}`)).size).toBe(5);
  });
});
