# Kubernetes Fundamentals: handoff (2026-12-12)

State of `docs/superpowers/plans/2026-12-12-kubernetes-fundamentals-course.md` (spec:
`docs/superpowers/specs/2026-12-12-kubernetes-fundamentals-course-design.md`), executed inline on `master` with the
user's consent, paused at the user's request. To resume: read this file, the plan, and the ledger
`.superpowers/sdd/2026-12-12-kubernetes-fundamentals-course/progress.md` (git-ignored; its `Task N: complete` lines
are authoritative), then continue with the executing-plans skill from Task 6.

## Done (committed on master, each verified on the live lab)

| Task | What | Commits |
|---|---|---|
| 1 | Hidden lab step `solution` (schema, compiler, labsession `Step.Solution`, `Definition.SandboxRequest`); `TestThePacksLabs` replays labs on the real API (probe must fail before, pass after; `ACADEMY_LIVE_CONTENT` overrides the content dir); challenge live subtests are `<pack>/<id>`; `.yamllint` ignores `.claude/` and `.superpowers/` | 7b3d48d |
| 2 | Section 1: lecture `from-containers-to-orchestration`, lab `meet-your-cluster`; core-pack lab count pinned "at least 6"; `internal/livelab` (an flock) so live-lab test packages take turns | 09bfcdf, 9ac5792, 9656ca2 |
| 3 | Section 2: lectures `objects-spec-and-status`, `imperative-and-declarative`, `output-formats`; quiz `kubectl-check`; lab `first-objects`; challenge `first-pod` | f90819e |
| 4 | Section 3: lectures `what-is-a-pod`, `pod-lifecycle`, `multi-container-pods`, `describe-and-events`; quiz `pods-check`; labs `debug-a-crashing-pod`, `init-containers`; challenge `sidecar-logger` | 11ba498 |
| 5 | Section 4: lectures `rolling-updates`, `recreate-or-rolling`; lab `roll-out-and-roll-back`; challenge `zero-downtime-rollout` | 2bf2142 |

Live timings (replays include each probe's "before" wait): first-objects 351 s, debug-a-crashing-pod 231 s,
init-containers 138 s, roll-out-and-roll-back 418 s, meet-your-cluster 4 s; challenges accepted in 20-48 s.

## Left

- **Task 6, section 5 (Services and DNS): written, not verified, NOT committed.** The files are already in the
  working tree (`labs/core/labs/expose-and-discover.yml`, lectures `services-and-endpoints`,
  `nodeport-and-traefik`, `service-discovery`, quiz `services-check`, challenge `find-me-by-name` with
  `provided/deployment.yaml`) and `course.yml` has the section (uncommitted diff). A copy is in
  `.superpowers/sdd/2026-12-12-kubernetes-fundamentals-course/drafts/section-5/`. Next: `make academy-validate`
  (with the env below), then
  `go test ./internal/labsession -run 'TestThePacksLabs/expose-and-discover$' -v -count=1 -timeout 40m` and
  `go test ./internal/challenge -run 'TestThePacksManifestChallenges/core/find-me-by-name' -v -count=1`, compare the
  logged output with the texts (resolv.conf, nslookup, `Hostname:`, the endpoints commands), `./opsforge verify` in
  `../opsforge`, commit `feat(course): Kubernetes Fundamentals section 5, Services and DNS`.
- **Task 7, section 6 + final quiz: not written.** Lectures `namespaces-and-contexts`, `where-the-system-lives`;
  challenge `wrong-selector` (three mismatches: Deployment selector vs template labels, Service selector, Service
  targetPort name; tests: Deployment ready, endpoints, client call returns `Hostname:`); quiz `fundamentals-final`
  (40 questions over sections 1-6, `draw: 25`, `pass: 70`, `shuffle: true`) at the end of section 6. Section 7
  (`When a region fails`, existing items) stays last.
- **Task 8:** course.yml outcomes/description (drop "This first version..."; it opens the Kubernetes track),
  syllabus marked built, the whole live run (`TestThePacksLabs`, `TestThePacksManifestChallenges`, `make check`
  with the env, `make e2e`, `verify`), CHANGELOG entry with the timings above, CLAUDE.md "Now" line.
- **Then:** the final whole-branch review (base `e348e26`), its fix pass, and finishing (the user decides push).

## Environment

- OpsForge 1.3.0's API runs from the main checkout (`cd ../opsforge && ./opsforge api serve`, 127.0.0.1:8091),
  started by Claude in the paused session; restart it if it is gone.
- Live tests need `ACADEMY_OPSFORGE_URL=http://127.0.0.1:8091` and `ACADEMY_OPSFORGE_TOKEN_FILE` = a mode-600 copy
  of `../opsforge/.opsforge/api-token` (the paused session's copy was in a temporary scratchpad: make a new one,
  e.g. `install -m 600 ../opsforge/.opsforge/api-token ~/.local/share/opsforge-academy/opsforge-token`).
- Not pushed: Academy master (all of the above plus eb8901a, the v1.3.0 contract pin) and OpsForge master's
  release commit bd3c3da with the tags `v1.3.0` and the moved `v1.2.0`.
- The user's own uncommitted files are untouched and never staged: `web/src/features/editor/editor-surface.tsx`,
  `web/src/features/editor/monaco-color.test.ts`, `docs/superpowers/plans/2026-12-06-opsforge-brand-just-courses.md`.

## Rulings so far (also in the ledger)

1. The demo lab's solution sits on its confirm step; the harness was proven live on a throwaway pack (the demo's
   `nodes` probe passes without action).
2. `TestThePacksLabs` drives `opsforgeapi.Sandboxes` directly (replay needs `Act`).
3. The web MSW fixture keeps the demo lab's old content hash (not compared; also on the opsforge-brand branch).
4. `.yamllint` ignores `.claude/` and `.superpowers/` (make check walked into the user's worktree).
5. Before section 1, the lab's demo/whoami and webapp/webapp pods were all on a-cp1 (scheduled while b and c were
   down), so `verify` failed; `rollout restart` of both Deployments fixed it.
6. Meet your cluster's answer files are flat (`nodes.txt`, ...), not under `answers/`.
7. The core pack's lab count test is "at least 6".
8. `internal/livelab` serializes live-lab test packages; `opsforgeapi`'s real tests wait on `ErrBusy` (parallel
   packages refused each other; one leaked sandbox was deleted by hand).
9. Per-section task-done runs the section's live subtests plus compiler/catalog tests; Task 8 runs everything.

Findings fixed from live runs: first-pod's requests test (a JSON-map comparison never matched), pods carry
topology region/zone labels copied from their node, `logs --previous` fails while the crashed container is still
current (lab, lecture, quiz and checklist corrected), the real `describe` output (`spec.containers{web}:` prefixes),
exit code 127, YAML choices with `: ` quoted, a rolled-back pod lingers while terminating. The zero-downtime
sampler was checked by hand to catch a dip (a variant with a readiness probe but `maxUnavailable: 1` gives 2).
