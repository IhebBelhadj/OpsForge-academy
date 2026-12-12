# Kubernetes Fundamentals, the whole course: design

Date: 2026-12-12. Status: approved (built on `master`).

## Intent

The user is learning Kubernetes and will take this course themselves. Course 1 (*Kubernetes Fundamentals*, pack
`core`, `labs/core/courses/kubernetes-fundamentals/`) holds today 5 lectures, 2 quizzes and 3 labs and no
challenge; `docs/kubernetes-syllabus.md` plans 19 lectures, 6 quizzes, 8 labs and 5 challenges. This project builds
the rest, all at once (the user takes it when it is complete and asks for changes from their own experience
afterwards), so that someone with basic shell skills and no Kubernetes can read the cluster, write and apply
manifests, run, update and roll back Deployments, expose them with Services and debug the common pod failures.

Course 1 is the entry to a track of four (syllabus: 2 Configuration and Workloads, 3 Networking and Scheduling
across Regions, 4 Production Kubernetes), each built later on top of it. So it is a foundation: it teaches what the
later courses assume, points ahead where a topic continues (readiness → Course 2, losing a region → Course 3) and
does not reach into their material.

## Goals

- Every item the syllabus lists for Course 1 exists, in its six sections, in the syllabus's order.
- Every lab and challenge works on the live lab (stretched layout) and every text matches what the cluster prints:
  checked by running it, not by reading.
- The checks are repeatable: after a later edit (the user's feedback), one command re-runs every new lab and
  challenge on the live lab, and Courses 2-4 reuse the same machinery for their labs.

## Non-goals

- Courses 2-4. Platform features beyond what the course strictly needs (one exception below: lab solutions for the
  live test).
- Rewriting the five existing lectures, two quizzes or three labs: they stay as they are unless a new item makes
  one wrong (a changed item's content hash marks its pass stale; the user has passes).

## Anti-goals (a failure even if it ships)

- A lab or challenge whose text claims output the cluster does not print, or a check that passes without the
  learner doing the step (or fails when they did).
- A quiz answer that depends on the lab's state of the day (which node runs CoreDNS) when it is a static key.
- A lab that leaves the cluster changed: teardown leaves `verify` green; nothing outside the lab's namespace stays.
- Lectures that read like a reference manual: the course teaches on *this* cluster (a-cp1, b-w1, c-w1, three
  regions), as the existing lectures do.

## Constraints

- Built on `master` (the user's decision). The unmerged branch `feat/opsforge-brand` (courses-only screens, OpsForge
  look, challenge solutions open) is left alone: this project stays out of the files it touches where it can
  (web, `openapi.yaml`); content files and the compiler are not on it, so the two land in either order.

- Content formats are the packs' (content-model.md): lectures Markdown with front matter (title, minutes,
  resources), quizzes YAML (choices, `answer`, `explain`, `see`, `draw` for the final), labs YAML (briefing, setup,
  steps with body, hints, check probe or quiz, teardown), challenges `challenge.yml` + `starter/` + `solution/`
  (+ `provided/`, `setup`), compiled by `academy compile` with every step checked by OpsForge's `validate-steps`.
- Labs use `namespace: auto` (`${ns}`), `needs: [k3s]`, `layout: stretched`; checks only observe; faults (a broken
  pod) go in `setup`; teardown cleans up. RAM: a lab adds at most 300 MiB of requests (syllabus).
- Images: pinned tags only. `traefik/whoami:v1.11.0` (already on the lab) for servers; a pinned `busybox` for
  clients and scripts. Each new image is pulled once in a live run before it is relied on.
- Challenges are graded as built (manifest grading: guard, learner account with the namespace's `admin`, cap of
  memory/CPU/storage, Pod Security baseline). A challenge must pass within the cap: at most 8 pods, 256 Mi and
  500m per container.
- House style: lectures 250-450 words like the existing five, IBM-Plex-sans pages, `[!NOTE]` alerts, commands as
  `opsforge kubectl ...` (never `./opsforge`), placeholders like `${node:c}` where a lab's text names a node.
- Quiz answers never leave the server (already so); lab texts are checked against live output (CLAUDE.md).

## Approaches considered

- **A. Section by section, verified on the lab as it goes (chosen by the user).** Section 1 complete (lectures,
  quiz, labs, challenge), run live, texts fixed, then section 2; later sections build on earlier ones, so a wrong
  claim is caught before it spreads. Slowest: six rounds of live runs.
- B. All text first, one verification pass at the end: faster to a draft, but an early mistake is copied into later
  sections and fixed many times.
- C. Parallel writers per section: the lab is one shared resource, so live runs cannot be parallel; voices drift.

## The course

Sections and items in order (new = to write; existing items unchanged). Counts: 15 new lectures, 4 new quizzes,
6 new labs, 5 challenges.

### 1. Kubernetes and your cluster
- 📖 new `from-containers-to-orchestration`; existing `control-plane-and-nodes`, `desired-state`.
- ❓ existing `architecture-check` (5 questions; the syllabus's 8 is a target, not a reason to change it).
- ⌨ new **Meet your cluster** (15 min): `get nodes -o wide`, `cluster-info`, `api-resources`, find the node running
  CoreDNS, count Traefik's pods. Checks read what the learner found against the live cluster: the learner writes
  answers into workspace files (e.g. `coredns-node.txt`) and a probe compares each with `kubectl` output, so the
  answer is right whatever node CoreDNS is on today (anti-goal: no static key for live facts).

### 2. Talking to the API with kubectl
- 📖 new `objects-spec-and-status` (API groups/versions, `kubectl explain`), new `imperative-and-declarative`,
  existing `labels-and-selectors`, new `output-formats` (`-o wide|yaml|json|jsonpath|custom-columns`).
- ❓ new `kubectl-check` (10).
- ⌨ new **First objects** (20 min): pod imperatively, dump to YAML, a manifest with two labels applied, select and
  delete by label. Checks: pod `hello` Running with `app=hello,tier=web`; no pod with `tier=old` (setup makes some).
- ⌨ existing **Nodes and regions**.
- 💻 **First pod** (easy): Pod `hello`, two labels, a named port, resource requests. Tests: Running; labels; port;
  requests set.

### 3. Pods
- 📖 new `what-is-a-pod`, `pod-lifecycle` (phases, container states, restart policy, CrashLoopBackOff back-off),
  `multi-container-pods` (sidecars, init containers), `describe-and-events`.
- ❓ new `pods-check` (10, including one "what is wrong in this `describe` output").
- ⌨ new **Debug a crashing pod** (20 min): setup applies a pod whose command exits 1 and one with an image tag
  that does not exist; the learner finds both (`get`/`describe`/`logs`) and fixes them. Checks: both Running, the
  restart count stops growing (sampled twice).
- ⌨ new **Init containers** (15 min): a pod whose init container waits for a Service that does not exist; the
  learner creates it. Checks: pod Initialized and Running.
- 💻 **Sidecar logger** (easy): app container writing a log file, sidecar tailing it, shared `emptyDir`. Tests:
  both containers Running; `kubectl logs -c sidecar` shows the app's lines.

### 4. Deployments and ReplicaSets
- 📖 existing `deployments-and-replicasets`; new `rolling-updates` (`maxSurge`, `maxUnavailable`, `rollout
  status/history/undo`), new `recreate-or-rolling` (and why readiness matters: preview of course 2).
- ❓ existing `deployments-check`.
- ⌨ new **Roll out and roll back** (20 min): `web` v1 → v2 → a v3 whose image does not exist, watch the stalled
  rollout, `undo`. Checks: image v2, all replicas ready, no pod of v3.
- ⌨ existing **Scale across regions**.
- 💻 **Zero-downtime rollout** (medium): never below 3 ready pods during a rollout, only ready pods served
  (`maxUnavailable: 0`, a readiness probe). Tests: 3 ready; then an action starts a rollout and a probe samples
  ready replicas until `rollout status` completes, expecting the minimum ≥ 3.

### 5. Services and DNS
- 📖 new `services-and-endpoints` (ClusterIP, EndpointSlices, kube-proxy), `nodeport-and-traefik` (NodePort; why
  LoadBalancer is off here, servicelb disabled; what Traefik does), `service-discovery` (CoreDNS, FQDN, search
  domains).
- ❓ new `services-check` (10).
- ⌨ new **Expose and discover** (20 min): expose `web` with a ClusterIP Service, call it by name from a client pod,
  break the selector and watch the endpoints empty, fix it. Checks: HTTP from a pod to `web.${ns}` succeeds;
  EndpointSlice has 3 addresses.
- 💻 **Find me by name** (easy): the demo pack's `find-me` grown into the syllabus's version: a provided Deployment,
  a Service on a named port reachable as `api.${ns}:8080`. Tests: HTTP from a client pod by DNS name.

### 6. Namespaces and the shape of a cluster
- 📖 new `namespaces-and-contexts`, `where-the-system-lives` (`kube-system`, Traefik, CoreDNS, local-path).
- 💻 **Wrong selector** (easy): three provided-as-starter manifests whose labels and selectors do not match.
  Tests: Deployment ready; Service has endpoints.
- ❓ new **Final quiz** (`fundamentals-final`): 40 questions over the course, 25 drawn, pass 70 %.

### 7. When a region fails (kept until Course 3 exists, then moved there)
- 📖 existing `node-heartbeats-and-eviction`; ⌨ existing **Losing a site**. The section says it previews Course 3.

`course.yml`: the outcomes and description rewritten to the full course (the description's "this first version"
paragraph goes); `badge: kubernetes-regions` unchanged (completion = every item, so the badge needs the new items
too: the user's existing award stays, awards are never taken back).

## Verification (per section, before the next)

1. `academy compile` with the real OpsForge API (every step validated).
2. Each new lab walked live by a test (below), then its texts compared with the live output it printed; each new
   challenge through `TestThePacksManifestChallenges` (solution accepted, starter not).
3. `verify` green on the lab after the section's runs; no sandbox left.
4. `make check` with `ACADEMY_OPSFORGE_*`.

### The one platform addition: lab solutions for the live test

Labs have no machine-readable answer today, so "passed live" was done by hand. Each new lab step gets a
`solution:` (the shell commands a learner would type), read only by a new live test `TestThePacksLabs` (labsession
on the real API: start, run each step's solution in the sandbox's workspace, check, expect pass; then a wrong
order or no action must fail the check where that is meaningful; finish; no sandbox left). `solution` is hidden from
every view like a challenge's solution (catalog views have no field for it), and adding it must not change the hash
of labs that do not have it (the compiler's hash rule: keep old content's hash). Existing labs get no solution in
this project. Hidden is the builder's call (labs have hints; showing solutions later needs no content change).

## Left to the builder

- Wording, examples and question choices within the formats and the style above.
- Exact probes, timeouts and setup commands, as long as they observe only and pass live.
- Minutes per item (estimate, then the live run's measurements).
- Whether `find-me` moves from the demo pack or the course gets its own `find-me-by-name` (the demo pack's stays
  for tests either way).
