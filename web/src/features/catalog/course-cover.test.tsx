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
    for (const id of ["k8s-intro", "kubernetes-fundamentals", "cloud-networking-basics", "algorithms"]) {
      const { container, unmount } = render(<CourseCover id={id} />);
      expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
      expect(container.querySelector("a, button, [tabindex]")).toBeNull();
      unmount();
    }
  });

  it("draws a poster of what the course is about, and the logo's rays for any other course", () => {
    const poster = (id: string) => {
      const { container, unmount } = render(<CourseCover id={id} />);
      const name = container.firstElementChild?.getAttribute("data-poster");
      unmount();
      return name;
    };
    expect(poster("kubernetes-fundamentals")).toBe("cluster");
    expect(poster("cloud-networking-basics")).toBe("network");
    expect(poster("algorithms")).toBe("brackets");
    expect(poster("k8s-intro")).toBe("rays");
    expect(poster("a-course-added-later")).toBe("rays");
  });
});
