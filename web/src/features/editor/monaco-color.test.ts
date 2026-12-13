import { describe, expect, it } from "vitest";

import { monacoColor } from "./editor-surface";

describe("monacoColor", () => {
  it("gives Monaco six-digit hex colours", () => {
    expect(monacoColor("#111")).toBe("#111111");
    expect(monacoColor("#AbC")).toBe("#AAbbCC");
    expect(monacoColor("#1b1c1e")).toBe("#1b1c1e");
  });
});
