import { describe, expect, it } from "vitest";

import { buttonVariants } from "./button";

describe("the link button", () => {
  // --primary is spark (#21aed5): 2.4:1 on light paper, too faint for text; spark-ink is the text shade (tokens.test)
  it("writes its text in spark-ink, not the spark fill colour", () => {
    const classes = buttonVariants({ variant: "link" }).split(" ");
    expect(classes).toContain("text-spark-ink");
    expect(classes).not.toContain("text-primary");
  });
});
