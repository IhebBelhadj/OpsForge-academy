# OpsForge brand, just courses, React Flow graphs: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the web app OpsForge's logo and a look built from it, strip it down to courses (no progress, streaks,
XP, levels or badges anywhere on screen), and draw every graph with React Flow.

**Architecture:** Web only (`web/`). The Go platform, the API contract and the packs do not change: `/progress`,
`/badges` and XP stay on the server, unused by the page (the web already never calls them; everything gamified runs
on `web/src/mock`). The look is a token swap in `web/src/styles/app.css` (the screens read tokens, so most of them
follow by themselves) plus the mark, the shell, the catalogue and the course page. The one live graph, the lab map,
moves to React Flow behind a small shared `components/flow` base that any later graph uses.

**Tech Stack:** React 19, Vite, TypeScript ~6.0, Tailwind 4, TanStack Router/Query, Vitest + Testing Library + MSW,
Playwright, `@xyflow/react` 13, `@fontsource/chakra-petch` 5.

**Spec:** the request of 2026-12-06 (use OpsForge's logo from the portfolio, change the look to match it, remove
progress and badges, "just courses", every graph in React Flow). The design below is that request made concrete.

## Design

The logo (portfolio `public/images/OpsForge_logo.png`, 400×300, no SVG anywhere) is a V of two lightning bolts:
crimson `#d5214b` left, cyan `#21aed5` right, lighter rays outside them (`#e44e71`, `#4fc3e3`), a pale pink spark
`#f6cfff` where they meet. Read as the product: one half builds, one half breaks ("learn distributed systems by
breaking them on purpose"). That split is the colour system:

- **spark (cyan)**: what works and what you can act on: links, the primary button, focus, the active place, the
  current item, healthy WAN links.
- **forge (crimson)**: what is broken: faults, cut links, failed checks, destructive actions. It replaces the old
  status red, so "broken" always wears the logo's red.
- Green stays for passed, amber for changed live. No other hue. No gradients, no shadows, no glow.

Ground: night navy (the portfolio's, the poster's), dark by default; a light theme stays available.

| Token | Dark (default) | Light |
|---|---|---|
| `--paper` (page) | `#0a1522` | `#f3f6fa` |
| `--surface` (cards) | `#0f1d2e` | `#ffffff` |
| `--enamel` (subtle fill) | `#16283d` | `#e8eef5` |
| `--enamel-deep` | `#1d3249` | `#dbe3ed` |
| `--rule` (1px borders) | `#1e3650` | `#d6dee8` |
| `--control` | `#2c4866` | `#b9c6d4` |
| `--ink` | `#e6edf5` | `#0b1726` |
| `--ink-soft` | `#8ea3ba` | `#4b5e73` |
| `--spark` (fills) | `#21aed5` | `#21aed5` |
| `--spark-ink` (text, links) | `#4fc3e3` | `#0a7499` |
| `--spark-soft` (tint) | `#0f3346` | `#e2f5fb` |
| `--red` (= forge, text and fills) | `#ef4f74` | `#c81d45` |
| `--red-soft` | `#3a1a26` | `#fde8ee` |
| `--green` / `--green-soft` | `#34c27a` / `#12301f` | `#1a7f4b` / `#e3f6ea` |
| `--amber` / `--amber-soft` | `#f5b544` / `#33280f` | `#9a5a00` / `#fff4dc` |
| `--band` (title band) / `--band-ink` / `--band-soft` | `#0f1d2e` / `#e6edf5` / `#8ea3ba` | `#0b1726` / `#ffffff` / `#a9b8c8` |
| `--term-bg` / `--term-fg` | `#07101a` / `#dbe4ee` | same |
| `--focus` | `#4fc3e3` | `#0a7499` |

`--ember*`, `--lamp*` "learner's own" roles and `--easy/--medium/--hard` collapse: `ember` → `spark` everywhere;
difficulty reads `easy` = green, `medium` = amber, `hard` = red (tokens kept, values point at those). shadcn's
`--primary` = spark with `--primary-foreground` = `#0a1522` (7.07:1). Measured pairs (WCAG): every text token on
`surface` and `paper` ≥ 4.5:1 in both themes.

Type, three faces with one job each:

- **Chakra Petch** 600/700: the wordmark, `h1`, `h2`, course titles on covers. Its chamfered corners are the bolts'
  cut edges; nothing else on the page is angular, so the headings carry the logo.
- **IBM Plex Sans** (kept): all UI text. **JetBrains Mono** (kept): code, terminal, paths. **Source Serif 4** (kept):
  lecture prose only.

Layout stays (header rail, centred `max-w-7xl` column, the player's own chrome). Cards: 1px `rule`, radius 6px, no
shadow. The one bold element is the **course cover**: the logo's ray pattern regenerated per course (crimson rays
from the left, cyan from the right, converging on a point whose position comes from the course id), the course
title over it in Chakra Petch. Everything around it stays quiet. Rules from the current look that stay: no tracked
uppercase labels, no zebra rows, no offset shadows.

## Global Constraints

- Web only: no change under `academy/`, `labs/`, `academy/api/openapi.yaml`, `academy/contract/`.
- Nothing on screen mentions progress, completion percentages, streaks, XP, levels, heatmaps, solved counts or
  badges. Pass/fail of the attempt in front of you (a check, a quiz result, a verdict) stays: that is feedback, not
  progress.
- Top-level pages: `/courses` and `/settings`. `/` redirects to `/courses`. `/roadmap`, `/practice`, `/profile`
  are gone (they fall to the not-found view).
- Logo colours exactly: `#d5214b`, `#21aed5`, `#e44e71`, `#4fc3e3`, `#f6cfff`.
- Every graph is `@xyflow/react` through `web/src/components/flow`; no hand-drawn SVG graphs remain.
- React Flow is loaded lazily (its own chunk): initial route JS stays ≤ 250 KB gzip (docs/frontend.md).
- Theme default is dark: no stored choice → `data-theme="dark"`. Cycle: dark → light → system → dark.
- `make check` and `make e2e` green at the end of every task that touches them; generated files
  (`routeTree.gen.ts`) regenerated and committed.
- Uncommitted work exists in `web/src/features/editor/` (monaco colours) and `academy/contract/`: commit or stash
  it before Task 1; never overwrite it.
- Commits: `feat(web): <message>`, ending with the session's Co-Authored-By line.

## Review Focus

- **Old bookmarks**: `/roadmap`, `/practice`, `/profile` must show "No such page" with a working link back, not a
  blank page or a crash (Task 1 test).
- **A stored theme from before**: `localStorage["opsforge-theme"] = "system"` must still mean system, `"light"`
  light; only a missing value means dark (Task 2 test).
- **Lab map with a link to an unknown site or a site count other than three**: no crash, the unknown link skipped,
  sites on a circle (Task 5 test).
- **Lab map in a narrow lab panel (≈ 320 px)**: fits the view, no scrollbars, nothing to drag or zoom by accident
  (Task 5: non-interactive props asserted; checked by eye in Task 7).
- **Reduced motion / keyboard**: the mark has no animation; React Flow's canvas is not a tab stop and its content
  is readable by a screen reader as a list (Task 5 test).

---

### Task 1: Just courses (remove progress, badges and the pages built on them)

**Files:**
- Delete: `web/src/features/{home,roadmap,practice,profile}/` (all files), `web/src/routes/{index,roadmap,practice,profile}.tsx`
- Create: `web/src/routes/index.tsx` (redirect only)
- Modify: `web/src/mock/data.ts` (keep only `Difficulty`), `web/src/mock/runtime.ts` (unchanged), `web/src/features/shell/{app-header,pages,command-palette}.tsx`, `web/src/routes/__root.tsx` (not-found link), `web/src/features/settings/settings.tsx`, `web/src/features/{quiz/quiz-view,lab/lab-view,challenge/challenge-view,challenge/code-challenge-view}.tsx`, `web/src/features/catalog/course-art.tsx` (drop `lit`), `web/e2e/shell.spec.ts`
- Delete if no import remains after the above: `web/src/components/ui/badge.tsx`, `web/src/components/lamp.tsx`
- Test: `web/src/features/shell/shell.test.tsx` (new), existing quiz/lab/challenge/settings tests updated

**Interfaces:**
- Produces: `pages = [{ to: "/courses", name: "Courses", icon: BookOpen }, { to: "/settings", name: "Settings", icon: Settings }]` in `pages.ts`; `CourseArt({ sections, className })` (no `lit`), replaced in Task 4.

- [ ] **Step 1: Write the failing tests** in `web/src/features/shell/shell.test.tsx` (using `renderRoute`):

```ts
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
  const [nav = document.body] = screen.getAllByRole("navigation", { name: "Main" });
  expect(within(nav).getAllByRole("link").map((l) => l.textContent)).toEqual(["Courses"]);
});
```

In the quiz, lab and code-challenge tests, change the XP expectations to their absence:
`expect(screen.queryByText(/XP/)).toBeNull()` after a pass (`code-challenge.test.tsx` line 154's `"+50 XP"`
becomes this). In `settings.test.tsx`: `expect(screen.queryByRole("button", { name: /progress/i })).toBeNull()`.

- [ ] **Step 2: Run them to see them fail**

Run: `cd web && pnpm vitest run src/features/shell src/features/quiz src/features/lab src/features/challenge src/features/settings`
Expected: FAIL (home renders at `/`, the header shows the streak, XP texts present).

- [ ] **Step 3: Remove**

Delete the four features and their routes. `routes/index.tsx` is `createFileRoute("/")({ beforeLoad: () => { throw redirect({ to: "/courses" }); } })`.
Header: mark, wordmark, nav from `pages` minus `/settings`, search, a settings icon link (`aria-label="Settings"`),
theme toggle; no `learner`/`levelFor`. Command palette: groups "Pages" (`pages`) and "Courses" from
`useQuery(queries.courses())`; drop `lines`/`problems`. Not-found: "Back to the courses" → `/courses`. Settings:
remove the "Progress" and "Start over" rows and the hint text mentioning XP ("Each hint takes 10 % off the lab's
XP." → no hint). Item views: remove every XP fact, "+N XP" result line and "(costs XP)"; quiz pass message becomes
`Passed.` (first pass) / `Passed again.`. `mock/data.ts` keeps `export type Difficulty = "easy" | "medium" | "hard";`
and nothing else. Run `pnpm gen` (route tree).

- [ ] **Step 4: Run tests, lint, types**

Run: `cd web && pnpm vitest run && pnpm lint && pnpm typecheck`
Expected: PASS, no unused-import errors.

- [ ] **Step 5: e2e** — in `e2e/shell.spec.ts` the not-found test clicks "Back to the courses" and expects
`/courses`. Run: `make e2e`. Expected: PASS.

- [ ] **Step 6: Commit** `feat(web): just courses: no progress, streaks, XP or badges on screen`

---

### Task 2: Tokens, type and the dark default

**Files:**
- Modify: `web/src/styles/app.css`, `web/src/app/theme-toggle.tsx`, `web/package.json` (+ `@fontsource/chakra-petch`), every `ember`/`lamp-off` class use (`grep -rn "ember\|lamp-off" web/src`)
- Test: `web/src/styles/tokens.test.ts` (new), `web/src/app/theme-toggle.test.tsx` (new), `web/e2e/shell.spec.ts`

**Interfaces:**
- Produces: Tailwind colours `paper surface enamel enamel-deep rule control ink ink-soft spark spark-ink spark-soft red red-soft green green-soft amber amber-soft band band-ink band-soft term-bg term-fg`; utility `font-display` (Chakra Petch). `ember-*` no longer exists. `Theme` default `"dark"`, `order = ["dark", "light", "system"]`.

- [ ] **Step 1: Write the failing tests**

`tokens.test.ts` imports `app.css?raw`, parses the `:root` block and the `[data-theme="light"]` block into maps,
and asserts:

```ts
const text = ["ink", "ink-soft", "spark-ink", "red", "green", "amber"];
for (const theme of ["dark", "light"])
  for (const t of text)
    for (const ground of ["surface", "paper"])
      it(`${theme}: ${t} on ${ground} ≥ 4.5:1`, () => expect(contrast(tokens[theme][t], tokens[theme][ground])).toBeGreaterThanOrEqual(4.5));
it("has no ember left", () => expect(css).not.toMatch(/--ember/));
```

(`contrast` is the WCAG relative-luminance ratio, written in the test file.)

`theme-toggle.test.tsx`: with empty localStorage, after importing the module `document.documentElement.dataset.theme`
is `"dark"`; with `"system"` stored it is unset; with `"light"` stored it is `"light"`; the toggle's label cycles
`Theme: dark. Switch to light` → `light … system` → `system … dark`.

- [ ] **Step 2: Run, expect FAIL** — `cd web && pnpm vitest run src/styles src/app`

- [ ] **Step 3: Implement**

`app.css`: `:root` holds the **dark** values from the Design table (dark is the base), `[data-theme="light"]` and
`@media (prefers-color-scheme: light) { :root:not([data-theme]) { … } }` hold the light ones; the `dark:` custom
variant follows the same rule (dark unless `data-theme="light"` or system-light with no `data-theme`). Rewrite the
file's head comment to describe the build/break split. `--font-display: "Chakra Petch", var(--font-sans)` in
`@theme`; `h1, h2 { font-family: var(--font-display) }` in the base layer. Import `@fontsource/chakra-petch/600.css`
and `700.css`. Map shadcn variables as in Design. Replace `ember` classes with `spark` (fills) or `spark-ink`
(text). `theme-toggle.tsx`: `stored()` returns `"dark"` when nothing is stored; `apply("system")` deletes the
attribute; order as in Interfaces.

- [ ] **Step 4: Run tests** — `cd web && pnpm vitest run && pnpm lint` → PASS

- [ ] **Step 5: e2e** — the theme test now expects, from a fresh page: `dark` attribute, click → `light`, click →
no attribute (system), reload keeps system, click → `dark`. `make e2e` → PASS.

- [ ] **Step 6: Commit** `feat(web): night navy tokens from the OpsForge logo, Chakra Petch headings`

---

### Task 3: The mark, the favicon and the shell

**Files:**
- Modify: `web/src/components/mark.tsx`, `web/public/favicon.svg`, `web/src/features/shell/app-header.tsx`, `web/src/routes/__root.tsx` (footer)
- Test: `web/src/components/mark.test.tsx` (new), `web/src/features/shell/shell.test.tsx`

**Interfaces:**
- Produces: `Mark({ className }: { className?: string })`: decorative (`aria-hidden`), fixed logo colours, scales by height (`h-6 w-auto` default).

- [ ] **Step 1: Write the failing tests**

```ts
it("is the OpsForge V in its five colours", () => {
  const { container } = render(<Mark />);
  const fills = [...container.querySelectorAll("path")].map((p) => p.getAttribute("fill"));
  expect(fills).toEqual(["#e44e71", "#4fc3e3", "#d5214b", "#21aed5", "#f6cfff"]);
  expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
});
```

`shell.test.tsx`: `getByRole("link", { name: "OpsForge Academy" })` has `href="/courses"`; the footer still has
the status lamp (`getByRole("status")`).

- [ ] **Step 2: Run, expect FAIL** — `cd web && pnpm vitest run src/components src/features/shell`

- [ ] **Step 3: Implement**

The mark, traced from the portfolio PNG and checked against it side by side (exact copy):

```tsx
<svg viewBox="40 60 324 180" aria-hidden focusable="false" className={cn("h-6 w-auto", className)}>
  <path fill="#e44e71" d="M44 64h26.5L96 108H75.5zM50 131h31l76 94z" />
  <path fill="#4fc3e3" d="M360 64h-26.5L308 108h20.5zM354 131h-31l-76 94z" />
  <path fill="#d5214b" d="M102 77h55.5L190 160h-16l28 54v21L127 146h10z" />
  <path fill="#21aed5" d="M302 77h-55.5L214 160h16l-28 54v21l75-89h-10z" />
  <path fill="#f6cfff" d="M202 214l-11 21h22z" />
</svg>
```

`favicon.svg`: the same five paths with `viewBox="40 40 324 220"` (square-ish padding), no background.
Header: `<Link to="/courses">` holding `<Mark />` and the wordmark `OpsForge` (Chakra Petch 700) + `Academy`
(Chakra Petch 600, `text-ink-soft`), with a real space between the two spans so the link's accessible name is
"OpsForge Academy". Header and footer on `bg-paper`
with a 1px `rule` bottom/top; active nav link: `text-ink` with a 2px `bg-spark` underline (replace `after:bg-ink`).

- [ ] **Step 4: Run tests** → PASS. Look at it: `make academy && ./academy/bin/academy serve --content labs`,
screenshot `/courses` in both themes; the mark reads at 24 px and in the 16 px favicon.

- [ ] **Step 5: Commit** `feat(web): the OpsForge mark in the header and the favicon`

---

### Task 4: Course covers, catalogue and course page

**Files:**
- Replace: `web/src/features/catalog/course-art.tsx` → `course-cover.tsx` (export `CourseCover`; update `index.ts`)
- Modify: `web/src/features/catalog/{course-card,catalogue}.tsx`, `web/src/features/course/course-page.tsx`
- Test: `web/src/features/catalog/course-cover.test.tsx` (new), `catalogue.test.tsx`, `course-page.test.tsx`

**Interfaces:**
- Produces: `CourseCover({ id, title, className }: { id: string; title?: string; className?: string })`; `focus(id: string): number` (exported for the test) → x position of the convergence point in a 320×180 box, in `[96, 224]`, stable per id (FNV-1a of `id`).

- [ ] **Step 1: Write the failing tests**

```ts
it("puts the same course's spark at the same place, and different courses apart", () => {
  expect(focus("k8s-intro")).toBe(focus("k8s-intro"));
  expect(new Set(["k8s-intro", "algorithms", "cloud-networking-basics"].map(focus)).size).toBe(3);
  for (const id of ["a", "zz", "kubernetes-fundamentals"]) {
    expect(focus(id)).toBeGreaterThanOrEqual(96);
    expect(focus(id)).toBeLessThanOrEqual(224);
  }
});
it("is decorative, the title is the card's", () => {
  const { container } = render(<CourseCover id="k8s-intro" title="Kubernetes introduction" />);
  expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
});
```

`catalogue.test.tsx`: no element matches `/progress|%|completed/i`; cards still link by title.

- [ ] **Step 2: Run, expect FAIL** — `cd web && pnpm vitest run src/features/catalog src/features/course`

- [ ] **Step 3: Implement**

Cover: 320×180 `fill-band` panel; from the left edge four crimson rays (`#d5214b`, `#e44e71` alternating, thin
triangles as in the mark's outer rays) and from the right four cyan (`#21aed5`, `#4fc3e3`), all converging on
`(focus(id), 150)`, a 6px `#f6cfff` spark there; ray angles fixed, only the focus moves. Title, when given, in
Chakra Petch 700, `band-ink`, top-left, max two lines. No hover scale (decorative motion on every card). Card:
cover (rounded 6px), title, subtitle, contents line, level as plain `text-ink-soft` text. Course page: band uses the
cover at the right instead of `CourseArt`; level chip `bg-spark-soft text-spark-ink`; primary "Start course"
button is spark. The catalogue's empty/error texts unchanged.

- [ ] **Step 4: Run tests** → PASS; screenshot `/courses` and `/courses/kubernetes-fundamentals`, both themes.

- [ ] **Step 5: Commit** `feat(web): course covers from the logo's rays; catalogue and course page restyled`

---

### Task 5: React Flow base and the lab map on it

**Files:**
- Create: `web/src/components/flow/{flow.tsx,flow.css,index.ts}`, `web/src/features/labmap/{site-node.tsx,wan-edge.tsx,layout.ts,layout.test.ts}`
- Modify: `web/src/features/labmap/{lab-map.tsx,index.ts}`, `web/package.json` (+ `@xyflow/react@^13.0.3`), `web/src/test/setup.ts`
- Test: `web/src/features/labmap/lab-map.test.tsx` (new), `layout.test.ts`; existing `player.test.tsx` keeps passing

**Interfaces:**
- Consumes: `LabState` from `@/api/client` (unchanged).
- Produces:
  - `Flow({ nodes, edges, nodeTypes, edgeTypes, label, className }: { nodes: Node[]; edges: Edge[]; nodeTypes: NodeTypes; edgeTypes: EdgeTypes; label: string; className?: string })`: a read-only diagram: `fitView`, `nodesDraggable={false}`, `nodesConnectable={false}`, `elementsSelectable={false}`, `panOnDrag={false}`, `zoomOnScroll={false}`, `zoomOnPinch={false}`, `zoomOnDoubleClick={false}`, `preventScrolling={false}`, `colorMode` from `useTheme()` (system → media query), wrapped in `<figure role="group" aria-label={label}>`. `flow.css` imports `@xyflow/react/dist/base.css` and maps React Flow's CSS variables to tokens (background `--enamel`, edge stroke `--control`, attribution in `--ink-soft`).
  - `layout(state: LabState): { nodes: Node<SiteData, "site">[]; edges: Edge<WanData, "wan">[] }` in `layout.ts`; `SiteData = { site: string; machines: { name: string; status: string }[] }`, `WanData = { condition: "ok" | "changed" | "cut"; rtt: string }`. Positions: the three-site triangle at the old coordinates (`a (110,80)`, `b (490,80)`, `c (300,250)`, minus half the node size), else a circle; each node `width: 160`, `height: 40 + 18 * max(machines, 1)` and four handles (`top|right|bottom|left`, source and target); an edge `a-b` picks the facing handles from the two positions; links naming an unknown site are skipped.
  - `LabMap({ state, className })` and `LiveLabMap({ className })` keep their names and props; `labChanged` unchanged and still exported from `features/labmap`. `index.ts` exports `LiveLabMap` as `lazy(() => import("./lab-map"))` wrapped in `Suspense` with the existing skeleton, so React Flow is its own chunk.

- [ ] **Step 1: jsdom support** — append to `src/test/setup.ts` what React Flow needs: a `DOMMatrixReadOnly` stub
(`m22` from `transform`'s scale) and `offsetWidth`/`offsetHeight` getters on `HTMLElement.prototype` returning
`parseFloat(style.width)`/`height` or 0 (React Flow's documented test setup).

- [ ] **Step 2: Write the failing tests**

`layout.test.ts`:

```ts
const s = state({ sites: ["a", "b", "c"], links: { "a-b": ok("40ms"), "b-c": cut(), "a-x": ok("1ms") } });
const { nodes, edges } = layout(s);
expect(nodes.map((n) => n.id)).toEqual(["a", "b", "c"]);
expect(edges.map((e) => e.id)).toEqual(["a-b", "b-c"]);            // a-x skipped
expect(edges[0]).toMatchObject({ sourceHandle: "right", targetHandle: "left", data: { condition: "ok", rtt: "40 ms" } });
expect(layout(state({ sites: ["a", "b", "c", "d", "e"], links: {} })).nodes).toHaveLength(5);  // circle, no throw
```

`lab-map.test.tsx` (render `<LabMap state={fixture} />` with the demo `lab/state` fixture from `src/test/server.ts`):

```ts
expect(screen.getByRole("group", { name: /^Lab map/ })).toBeInTheDocument();
for (const r of ["Region a", "Region b", "Region c"]) expect(screen.getByText(r)).toBeInTheDocument();
expect(screen.getByText("40 ms")).toBeInTheDocument();             // edge label
const list = screen.getByRole("list", { name: "Links" });          // sr-only summary
expect(within(list).getByText("a-b: as configured, 40 ms")).toBeInTheDocument();
expect(document.querySelector(".react-flow__pane")).not.toHaveAttribute("tabindex");
```

- [ ] **Step 3: Run, expect FAIL** — `cd web && pnpm vitest run src/features/labmap`

- [ ] **Step 4: Implement**

`SiteNode`: a `surface` card, 1px `rule` border (2px `red` when a machine is down), "Region {site}" in Chakra Petch
600, machines in mono with a status dot (`green` running, `red` otherwise, `(Status)` after the name), hidden
handles. `WanEdge`: `getStraightPath`; stroke `spark` (ok), `amber` (changed), `red` dashed `4 10` (cut), width 4;
label through `EdgeLabelRenderer`: a `paper` pill with the RTT or "cut". The figure's legend stays (same four
entries, new colours) and an `sr-only` `<ul aria-label="Links">` lists `{id}: {as configured|changed live|cut}, {rtt}`.
Delete the old SVG drawing.

- [ ] **Step 5: Run all web tests and the build budget**

Run: `cd web && pnpm vitest run && pnpm build`
Expected: PASS; in Vite's output React Flow appears in a lab-map chunk, not in the entry chunk; entry ≤ 250 KB gzip.

- [ ] **Step 6: e2e** — `make e2e` (the lab spec opens the lab view; the map renders from the fake). Expected: PASS.

- [ ] **Step 7: Commit** `feat(web): the lab map on React Flow, a shared read-only flow base for graphs`

---

### Task 6: Player, lab, quiz and editor in the new look

**Files:**
- Modify: whatever the screenshots show still wearing the old look; expected: `features/player/player.tsx` (current item = `spark`), `features/lab/lab-view.tsx` (failed check = `red`, fault banner), `features/quiz/quiz-view.tsx` (result colours), `features/challenge/code-challenge-view.tsx` (verdict lamps), `components/difficulty.tsx` (`easy/medium/hard` → green/amber/red), `features/terminal/xterm.ts` (theme from `--term-*`)
- Test: existing tests (no new behaviour)

- [ ] **Step 1: Screenshot pass** — with the platform running on the fake (`make e2e`'s setup, or `pnpm dev` against
`academy/bin/opsforge-fake`), capture a lecture, a quiz (open and result), a lab (map, terminal, editor, failed
check), a code challenge (wrong answer, accepted), in both themes, at 1280 px and 390 px.
- [ ] **Step 2: Fix each mismatch against the Design section** (old orange, pure black/grey chrome, a status red
that is not `--red`, any remaining XP/progress text). Classes only; no behaviour changes.
- [ ] **Step 3: Run** `cd web && pnpm vitest run && pnpm lint` → PASS; re-screenshot the same set.
- [ ] **Step 4: Commit** `feat(web): the course player in the OpsForge look`

---

### Task 7: Docs, CLAUDE.md, changelog, full check

**Files:**
- Modify: `docs/design.md` (routes table, catalogue §1 without "My learning"/progress, lab map on React Flow), `docs/frontend.md` (Theming: tokens and dark default; Stack: `@xyflow/react`; "every graph uses `components/flow`"), `CLAUDE.md` ("Academy web look" paragraph rewritten to this Design; "Academy web screens": features list and routes without home/roadmap/practice/profile, `LiveLabMap` on React Flow, test stubs for React Flow), `CHANGELOG.md` (entry with: entry chunk gzip before/after, lab-map chunk gzip, number of files removed)

- [ ] **Step 1: Update the docs** as listed; every claim checked against the code.
- [ ] **Step 2: Full verification** — `make check` and `make e2e`. Expected: both PASS.
- [ ] **Step 3: Final look** — screenshots of `/courses`, a course page, a lab with a cut link (`w.opsforge`'s fake
state or a fixture), both themes, 1280 and 390 px; Lighthouse accessibility 100 on `/courses` and a course page.
- [ ] **Step 4: Commit** `feat(web): docs for the OpsForge look and the courses-only site`
