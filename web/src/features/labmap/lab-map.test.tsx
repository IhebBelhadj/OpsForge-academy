import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { labStateFixture } from "@/test/server";

import { LabMap } from "./lab-map";

describe("the lab map", () => {
  it("draws the regions with their machines and the links with their delay", async () => {
    render(<LabMap state={labStateFixture} />);
    expect(screen.getByRole("group", { name: /^Lab map/ })).toBeInTheDocument();
    for (const region of ["Region a", "Region b", "Region c"])
      expect(await screen.findByText(region)).toBeInTheDocument();
    expect(screen.getByText("c-w1 (Stopped)")).toBeInTheDocument();
    expect(screen.queryByText("a-gw")).not.toBeInTheDocument();
    expect(await screen.findByText("40 ms")).toBeInTheDocument(); // an edge's label
  });

  it("lists the links for a screen reader", () => {
    render(<LabMap state={labStateFixture} />);
    const list = screen.getByRole("list", { name: "Links" });
    expect(
      within(list)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual(["a-b: as configured, 40 ms", "a-c: cut, 120 ms", "b-c: changed live, 200 ms"]);
  });

  it("is a picture to read, not a canvas to move: nothing to drag, pan or tab into", () => {
    const { container } = render(<LabMap state={labStateFixture} />);
    expect(container.querySelector(".react-flow__pane")).not.toHaveAttribute("tabindex");
    expect(container.querySelector(".react-flow__node.draggable")).toBeNull();
    expect(container.querySelector(".react-flow__pane.draggable")).toBeNull();
  });

  it("has no tab stop or link inside the drawing, which screen readers skip for the list", () => {
    const { container } = render(<LabMap state={labStateFixture} />);
    const drawing = container.querySelector(".of-flow");
    expect(drawing).toHaveAttribute("aria-hidden", "true");
    expect(drawing?.querySelectorAll("a, button, [tabindex]")).toHaveLength(0);
  });
});
