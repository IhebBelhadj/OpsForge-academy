import { Link } from "@tanstack/react-router";
import { Settings } from "lucide-react";

import { ThemeToggle } from "@/app/theme-toggle";
import { Mark } from "@/components/mark";
import { Button } from "@/components/ui/button";

import { CommandPalette } from "./command-palette";
import { pages } from "./pages";

const nav = pages.filter((p) => p.to !== "/settings");

const link =
  "relative flex items-center px-3 text-sm font-medium text-ink-soft transition-colors hover:text-ink data-[status=active]:text-ink data-[status=active]:after:absolute data-[status=active]:after:inset-x-3 data-[status=active]:after:bottom-0 data-[status=active]:after:h-0.5 data-[status=active]:after:bg-spark";

/** The top bar: the mark and name, the courses, search, settings and the theme. */
export function AppHeader() {
  return (
    <header className="sticky top-0 z-30 border-b border-rule bg-paper">
      <div className="mx-auto flex h-14 max-w-7xl items-stretch gap-2 px-4 sm:px-6 md:gap-6">
        <Link to="/courses" className="flex items-center gap-2.5 font-display text-lg leading-none text-ink">
          <Mark className="h-7" />
          <span className="font-bold">OpsForge</span>{" "}
          <span className="-ml-1 hidden font-semibold text-ink-soft sm:inline">Academy</span>
        </Link>
        <nav aria-label="Main" className="flex items-stretch">
          {nav.map((p) => (
            <Link key={p.to} to={p.to} className={link}>
              {p.name}
            </Link>
          ))}
        </nav>
        <div className="ml-auto flex items-center gap-1 sm:gap-2">
          <CommandPalette />
          <Button asChild variant="ghost" size="icon">
            <Link to="/settings" aria-label="Settings">
              <Settings aria-hidden />
            </Link>
          </Button>
          <ThemeToggle />
        </div>
      </div>
    </header>
  );
}
