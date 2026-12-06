import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Mark } from "./mark";

describe("the mark", () => {
  it("is the OpsForge V in its five colours", () => {
    const { container } = render(<Mark />);
    const fills = [...container.querySelectorAll("path")].map((p) => p.getAttribute("fill"));
    expect(fills).toEqual(["#e44e71", "#4fc3e3", "#d5214b", "#21aed5", "#f6cfff"]);
    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
  });
});
