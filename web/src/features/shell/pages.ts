import { BookOpen, Settings } from "lucide-react";

/** The app's top-level pages, in the header and the command palette. */
export const pages = [
  { to: "/courses", name: "Courses", icon: BookOpen },
  { to: "/settings", name: "Settings", icon: Settings },
] as const;
