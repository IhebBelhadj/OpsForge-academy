import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

// Read from disk: Vitest hands CSS imports to the tests empty (tests run from web/)
const css = readFileSync(join(process.cwd(), "src/styles/app.css"), "utf8");

/** The custom properties of the first rule whose selector is exactly `selector` (comments stripped). */
function block(selector: string): Record<string, string> {
  const text = css.replace(/\/\*[\s\S]*?\*\//g, "");
  const at = text.indexOf(`${selector} {`);
  if (at < 0) throw new Error(`no rule ${selector}`);
  const body = text.slice(text.indexOf("{", at) + 1, text.indexOf("}", at));
  return Object.fromEntries(
    [...body.matchAll(/--([\w-]+):\s*([^;]+);/g)].map((m): [string, string] => [m[1] ?? "", (m[2] ?? "").trim()]),
  );
}

function luminance(hex: string) {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
  const f = (c: number) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
  return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
}

/** WCAG 2 contrast ratio of two #rrggbb colours. */
function contrast(a = "", b = "") {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return ((hi ?? 0) + 0.05) / ((lo ?? 0) + 0.05);
}

const themes = { dark: block(":root"), light: block(':root[data-theme="light"]') };
const text = ["ink", "ink-soft", "spark-ink", "red", "green", "amber"];

describe("the tokens", () => {
  for (const [theme, tokens] of Object.entries(themes))
    for (const t of text)
      for (const ground of ["surface", "paper"])
        it(`${theme}: ${t} on ${ground} is at least 4.5:1`, () => {
          expect(contrast(tokens[t], tokens[ground])).toBeGreaterThanOrEqual(4.5);
        });

  it("keeps the logo's colours", () => {
    expect(themes.dark.spark).toBe("#21aed5");
    expect(themes.light.spark).toBe("#21aed5");
  });

  it("gives the system's light theme the pinned light theme's values", () => {
    expect(block(":root:not([data-theme])")).toEqual(themes.light);
  });

  it("has no ember left", () => {
    expect(css).not.toMatch(/ember/);
  });
});
