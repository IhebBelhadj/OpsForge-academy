import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { renderRoute } from "@/test/render";

describe("the shell", () => {
  it("sends / to the courses", async () => {
    renderRoute("/");
    expect(await screen.findByRole("heading", { level: 1, name: "Courses" })).toBeInTheDocument();
  });

  it.each(["/roadmap", "/practice", "/profile"])("%s is no longer a page", async (path) => {
    renderRoute(path);
    expect(await screen.findByRole("heading", { name: "No such page" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to the courses" })).toHaveAttribute("href", "/courses");
  });

  it("shows no streak, level or XP in the header", async () => {
    renderRoute("/courses");
    const banner = await screen.findByRole("banner");
    expect(within(banner).queryByText(/streak|level|XP/i)).toBeNull();
    expect(within(banner).queryByRole("link", { name: /streak|level/i })).toBeNull();
    const [nav = document.body] = screen.getAllByRole("navigation", { name: "Main" });
    expect(
      within(nav)
        .getAllByRole("link")
        .map((l) => l.textContent),
    ).toEqual(["Courses"]);
    expect(within(banner).getByRole("link", { name: "Settings" })).toHaveAttribute("href", "/settings");
  });

  it("names the site with the mark, linking to the courses, and keeps the lamp in the footer", async () => {
    renderRoute("/courses");
    const banner = await screen.findByRole("banner");
    expect(within(banner).getByRole("link", { name: "OpsForge Academy" })).toHaveAttribute("href", "/courses");
    expect(screen.getByRole("status")).toBeInTheDocument();
  });
});
