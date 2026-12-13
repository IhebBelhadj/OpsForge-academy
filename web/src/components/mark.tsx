import { cn } from "@/lib/utils";

/** OpsForge's mark: a V of two lightning bolts, crimson (what breaks) and cyan (what works), in the logo's own
 * colours in both themes. Traced from the portfolio's logo. Decorative: the wordmark beside it is the name. */
export function Mark({ className }: { className?: string }) {
  return (
    <svg viewBox="40 60 324 180" aria-hidden focusable="false" className={cn("h-6 w-auto", className)}>
      <path fill="#e44e71" d="M44 64h26.5L96 108H75.5zM50 131h31l76 94z" />
      <path fill="#4fc3e3" d="M360 64h-26.5L308 108h20.5zM354 131h-31l-76 94z" />
      <path fill="#d5214b" d="M102 77h55.5L190 160h-16l28 54v21L127 146h10z" />
      <path fill="#21aed5" d="M302 77h-55.5L214 160h16l-28 54v21l75-89h-10z" />
      <path fill="#f6cfff" d="M202 214l-11 21h22z" />
    </svg>
  );
}
