import { createFileRoute, redirect } from "@tanstack/react-router";

/** The site is its courses: the root goes straight to the catalogue. */
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    // eslint-disable-next-line @typescript-eslint/only-throw-error -- the router's redirects are thrown, not errors
    throw redirect({ to: "/courses" });
  },
});
