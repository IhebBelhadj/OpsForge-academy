import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { CourseCover, focus, rise } from "./course-cover";

describe("a course's cover", () => {
  it("puts the same course's spark at the same place, and different courses apart", () => {
    expect(focus("k8s-intro")).toBe(focus("k8s-intro"));
    expect(new Set(["k8s-intro", "algorithms", "cloud-networking-basics"].map(focus)).size).toBe(3);
    for (const id of ["a", "zz", "kubernetes-fundamentals", ""]) {
      expect(focus(id)).toBeGreaterThanOrEqual(96);
      expect(focus(id)).toBeLessThanOrEqual(224);
    }
  });

  it("raises each course's meeting point to a height of its own", () => {
    const ids = ["cloud-networking-basics", "kubernetes-fundamentals", "algorithms"];
    expect(new Set(ids.map(rise)).size).toBe(3);
    for (const id of [...ids, "", "a"]) {
      expect(rise(id)).toBeGreaterThanOrEqual(104);
      expect(rise(id)).toBeLessThanOrEqual(160);
    }
    expect(rise("algorithms")).toBe(rise("algorithms"));
  });

  it("is decorative: the card's heading names the course", () => {
    const { container } = render(<CourseCover id="k8s-intro" />);
    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
  });
});
