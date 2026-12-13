import { lazy, Suspense } from "react";

import { Skeleton } from "@/components/ui/skeleton";

export { labChanged } from "./changed";

// React Flow loads with the map, in a chunk of its own, not with the page
const Live = lazy(() => import("./lab-map").then((m) => ({ default: m.LiveLabMap })));

/** The lab map of the lab as it is now; React Flow loads the first time one is shown. */
export function LiveLabMap({ className }: { className?: string | undefined }) {
  return (
    <Suspense fallback={<Skeleton aria-label="Loading the lab map" className="aspect-[600/340] w-full" />}>
      <Live className={className} />
    </Suspense>
  );
}
