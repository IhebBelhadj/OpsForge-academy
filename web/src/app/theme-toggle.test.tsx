import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

/** The theme module as a fresh page would load it, with `stored` in localStorage. */
async function load(stored?: string) {
  localStorage.clear();
  if (stored) localStorage.setItem("opsforge-theme", stored);
  delete document.documentElement.dataset.theme;
  vi.resetModules();
  return import("./theme-toggle");
}

afterEach(() => {
  localStorage.clear();
  delete document.documentElement.dataset.theme;
});

describe("the theme", () => {
  it("is dark when nothing was chosen", async () => {
    await load();
    expect(document.documentElement.dataset.theme).toBe("dark");
  });

  it("keeps a choice made before: system follows the desktop, light stays light", async () => {
    await load("system");
    expect(document.documentElement.dataset.theme).toBeUndefined();
    await load("light");
    expect(document.documentElement.dataset.theme).toBe("light");
  });

  it("cycles dark, light, system from the header", async () => {
    const user = userEvent.setup();
    const { ThemeToggle } = await load();
    render(<ThemeToggle />);
    await user.click(screen.getByRole("button", { name: "Theme: dark. Switch to light" }));
    expect(document.documentElement.dataset.theme).toBe("light");
    await user.click(screen.getByRole("button", { name: "Theme: light. Switch to system" }));
    expect(document.documentElement.dataset.theme).toBeUndefined();
    await user.click(screen.getByRole("button", { name: "Theme: system. Switch to dark" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
