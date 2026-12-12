import type { ReactNode } from "react";

import type { Item } from "@/api/client";

import { CodeChallengeView } from "./code-challenge-view";
import { ManifestChallengeView } from "./manifest-challenge-view";

/** A challenge in the player: a coding challenge (code judged in the lab) or a manifest one (applied and tested). */
export function ChallengeView(props: { item: Item; number: string; next?: ReactNode }) {
  const challenge = props.item.challenge;
  if (!challenge) return null;
  return challenge.code ? (
    <CodeChallengeView {...props} challenge={challenge} code={challenge.code} />
  ) : (
    <ManifestChallengeView {...props} challenge={challenge} />
  );
}
