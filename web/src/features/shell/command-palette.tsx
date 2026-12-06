import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useEffect, useState } from "react";

import { queries } from "@/api/client";
import { Button } from "@/components/ui/button";
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";

import { pages } from "./pages";

/** Ctrl+K (design.md §6): jump to a page or a course. */
export function CommandPalette() {
  const courses = useQuery(queries.courses());
  const [open, setOpen] = useState(false);
  const navigate = useNavigate();

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key.toLowerCase() === "k" && (e.ctrlKey || e.metaKey)) {
        e.preventDefault();
        setOpen((o) => !o);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
    };
  }, []);

  function go(to: () => Promise<void>) {
    setOpen(false);
    void to();
  }

  return (
    <>
      <Button
        variant="outline"
        size="sm"
        className="hidden w-64 justify-start rounded-full border-transparent bg-enamel font-normal text-ink-soft hover:bg-enamel-deep lg:inline-flex"
        onClick={() => {
          setOpen(true);
        }}
      >
        <Search aria-hidden />
        Search
        <kbd className="ml-auto rounded-sm bg-surface px-1.5 font-sans text-xs text-ink-soft">Ctrl K</kbd>
      </Button>
      <Button
        variant="ghost"
        size="icon"
        className="lg:hidden"
        aria-label="Search"
        onClick={() => {
          setOpen(true);
        }}
      >
        <Search />
      </Button>
      <CommandDialog
        open={open}
        onOpenChange={setOpen}
        title="Search"
        description="Go to a page or a course"
        className="bg-surface"
      >
        <CommandInput placeholder="Search pages and courses" />
        <CommandList>
          <CommandEmpty>Nothing matches. Try a course title, like “Kubernetes”.</CommandEmpty>
          <CommandGroup heading="Pages">
            {pages.map((p) => (
              <CommandItem
                key={p.to}
                onSelect={() => {
                  go(() => navigate({ to: p.to }));
                }}
              >
                <p.icon aria-hidden />
                {p.name}
              </CommandItem>
            ))}
          </CommandGroup>
          {courses.data?.length ? (
            <CommandGroup heading="Courses">
              {courses.data.map((c) => (
                <CommandItem
                  key={c.id}
                  value={`${c.title} ${c.subtitle}`}
                  onSelect={() => {
                    go(() => navigate({ to: "/courses/$course", params: { course: c.id } }));
                  }}
                >
                  {c.title}
                </CommandItem>
              ))}
            </CommandGroup>
          ) : null}
        </CommandList>
      </CommandDialog>
    </>
  );
}
