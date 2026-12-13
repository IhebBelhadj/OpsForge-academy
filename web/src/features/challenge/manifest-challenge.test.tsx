import { act, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { components } from "@/api/schema";
import type { EditorSurfaceProps } from "@/features/editor";
import { renderRoute } from "@/test/render";
import { fixtures, http, HttpResponse, server } from "@/test/server";

type Schemas = components["schemas"];

vi.mock("@/features/lecture/highlight", () => ({ highlight: () => Promise.resolve(null) }));

// jsdom cannot run Monaco: the editor is a text area on the file shown
vi.mock("@/features/editor/editor-surface", () => ({
  EditorSurface: ({ path, text, onEdit, readOnly }: EditorSurfaceProps) => (
    <textarea
      aria-label={`Edit ${path}`}
      value={text}
      readOnly={readOnly}
      onChange={(e) => {
        onEdit(path, e.target.value);
      }}
    />
  ),
}));

const starter = "apiVersion: v1\nkind: Pod\nmetadata:\n  name: web\n";
const web = "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: web\n";

/** first-pod as a manifest challenge with a provided file and two hints. */
const base = fixtures.items["first-pod"];
const challenge: NonNullable<Schemas["Item"]["challenge"]> = {
  ...base.challenge,
  starter: { "pod.yaml": starter },
  provided: { "web.yaml": web },
  tests: ["pod is ready"],
  hints: 2,
  hints_opened: [],
};
const firstPod: Schemas["Item"] = { ...base, challenge };

const problem = (status: number, type: string, detail: string) =>
  HttpResponse.json(
    { type, title: "Refused", status, detail },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

/** The platform judging first-pod: files holding "wrong" fail the test, "bad" are refused by kubectl, "namespace"
 * by the guard (422); submissions and opened hints are kept. */
function judge() {
  const submissions: Schemas["Submission"][] = [];
  const hints = ["The kind is `Pod`.", "Name it `web`."];
  let opened = 0;
  const outcome = (text: string, submit: boolean): Schemas["ChallengeOutcome"] => {
    const bad = text.includes("bad");
    const wrong = text.includes("wrong");
    const base = { cases: [], seconds: submit ? 5.5 : 0, xp: 0, output: "" };
    if (!submit) {
      return {
        ...base,
        verdict: bad ? "invalid_manifest" : "accepted",
        passed: bad ? 0 : 1,
        total: 1,
        files: [
          {
            name: "pod.yaml",
            ok: !bad,
            output: bad ? 'error: unknown field "spec.contaner"' : "pod/web created (server dry run)",
          },
        ],
      };
    }
    const accepted = !bad && !wrong;
    return {
      ...base,
      verdict: bad ? "invalid_manifest" : wrong ? "wrong_answer" : "accepted",
      passed: accepted ? 1 : 0,
      total: 1,
      output: bad ? 'error: unknown field "spec.contaner"' : "",
      tests: bad
        ? [{ name: "pod is ready", status: "not_run" }]
        : [
            {
              name: "pod is ready",
              status: accepted ? "passed" : "failed",
              ...(accepted
                ? {}
                : {
                    expectations: [{ metric: "ready.value", want: "== 3", got: 2, passed: false, checked: true }],
                  }),
            },
          ],
      xp: accepted && !submissions.some((s) => s.verdict === "accepted") ? 50 : 0,
      submission: submissions.length + 1,
    };
  };
  const operation = (result: Schemas["ChallengeOutcome"], kind: string) => ({
    id: `op-${kind}`,
    kind,
    subject: "k8s-intro/first-pod",
    status: "done" as const,
    result,
    error: null,
    created_at: "2026-12-12T10:00:00Z",
    finished_at: "2026-12-12T10:00:01Z",
  });
  server.use(
    http.get("*/api/v1/courses/k8s-intro/items/first-pod", () =>
      HttpResponse.json({ ...firstPod, challenge: { ...challenge, hints_opened: hints.slice(0, opened) } }),
    ),
    http.post("*/api/v1/courses/k8s-intro/items/first-pod/runs", async ({ request }) => {
      const body = (await request.json()) as Schemas["ManifestRequest"];
      const text = Object.values(body.files).join("\n");
      if (text.includes("namespace")) {
        return problem(422, "/problems/invalid-manifest", "pod.yaml: metadata.namespace is not allowed");
      }
      return HttpResponse.json(operation(outcome(text, false), "challenge.run"), { status: 202 });
    }),
    http.post("*/api/v1/courses/k8s-intro/items/first-pod/submissions", async ({ request }) => {
      const body = (await request.json()) as Schemas["ManifestRequest"];
      const result = outcome(Object.values(body.files).join("\n"), true);
      submissions.unshift({
        id: submissions.length + 1,
        language: "yaml",
        files: body.files,
        verdict: result.verdict,
        passed: result.passed,
        total: result.total,
        seconds: result.seconds,
        xp: result.xp,
        submitted_at: "2026-12-12T10:00:00Z",
        result,
      });
      return HttpResponse.json(operation(result, "challenge.submit"), { status: 202 });
    }),
    http.get("*/api/v1/courses/k8s-intro/items/first-pod/submissions", () => HttpResponse.json({ submissions })),
    http.get("*/api/v1/courses/k8s-intro/items/first-pod/solution", () =>
      HttpResponse.json({ files: { "pod.yaml": "apiVersion: v1\nkind: Pod # the reference\n" } }),
    ),
    http.post("*/api/v1/courses/k8s-intro/items/first-pod/hints", () => {
      if (opened >= hints.length) return problem(409, "/problems/no-more-hints", "every hint is open");
      opened++;
      return HttpResponse.json({ index: opened - 1, hint: hints[opened - 1], hints_used: opened });
    }),
  );
}

async function type(user: ReturnType<typeof userEvent.setup>, text: string) {
  const editor = await screen.findByRole("textbox", { name: "Edit pod.yaml" });
  // jsdom lays out at 0×0: the resizable panels take a click inside for a divider grab, so focus the editor
  editor.focus();
  await user.clear(editor);
  await user.keyboard(text);
}

describe("a manifest challenge", () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it("dry-runs each file and shows kubectl's words", async () => {
    judge();
    const user = userEvent.setup();
    renderRoute("/learn/k8s-intro/first-pod");
    expect(await screen.findByRole("textbox", { name: "Edit pod.yaml" })).toHaveValue(starter);
    await user.click(screen.getByRole("button", { name: "Run" }));
    expect(await screen.findByText("pod/web created (server dry run)")).toBeInTheDocument();
    expect(screen.getByText("Valid manifest")).toBeInTheDocument();

    await type(user, "bad");
    await user.click(screen.getByRole("button", { name: "Run" }));
    expect(await screen.findByText('error: unknown field "spec.contaner"')).toBeInTheDocument();
    expect(screen.getByText("Invalid manifest")).toBeInTheDocument();
  });

  it("shows the grader's refusal", async () => {
    judge();
    const user = userEvent.setup();
    renderRoute("/learn/k8s-intro/first-pod");
    await type(user, "namespace");
    await user.click(screen.getByRole("button", { name: "Run" }));
    expect(await screen.findByText("pod.yaml: metadata.namespace is not allowed")).toBeInTheDocument();
  });

  it("submits: a failed test with what it measured, then accepted, the submissions and the solution", async () => {
    judge();
    const user = userEvent.setup();
    renderRoute("/learn/k8s-intro/first-pod");
    await type(user, "wrong");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(await screen.findByText("Wrong answer")).toBeInTheDocument();
    expect(screen.getByText("pod is ready", { selector: "li *" })).toBeInTheDocument();
    expect(screen.getByText("ready.value == 3, got 2")).toBeInTheDocument();

    await type(user, "right");
    await user.click(screen.getByRole("button", { name: "Submit" }));
    expect(await screen.findByText("Ready in 5.5 s")).toBeInTheDocument();
    expect(screen.queryByText(/XP/)).toBeNull();
    expect(await screen.findByRole("tab", { name: "Submissions (2)" })).toBeInTheDocument();
    act(() => {
      screen.getByRole("tab", { name: "Submissions (2)" }).focus();
    });
    const table = screen.getByRole("table");
    expect(within(table).getAllByRole("row")).toHaveLength(3);
    expect(within(table).getByText("Wrong answer")).toBeInTheDocument();
    act(() => {
      screen.getByRole("tab", { name: "Solution" }).focus();
    });
    expect(await screen.findByText(/kind: Pod # the reference/)).toBeInTheDocument();
  });

  it("shows the reference solution before any submission", async () => {
    judge();
    renderRoute("/learn/k8s-intro/first-pod");
    const tab = await screen.findByRole("tab", { name: "Solution" });
    act(() => {
      tab.focus();
    });
    expect(await screen.findByText(/kind: Pod # the reference/)).toBeInTheDocument();
  });

  it("opens hints one by one", async () => {
    judge();
    const user = userEvent.setup();
    renderRoute("/learn/k8s-intro/first-pod");
    await user.click(await screen.findByRole("button", { name: /Show hint 1 of 2/ }));
    expect(await screen.findByText("Pod")).toBeInTheDocument();
    expect(screen.getByText("1 of 2 hints used")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /Show hint 2 of 2/ }));
    expect(await screen.findByText("2 of 2 hints used")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Show hint/ })).not.toBeInTheDocument();
  });

  it("shows the hints opened before, after a reload", async () => {
    judge();
    const user = userEvent.setup();
    const first = renderRoute("/learn/k8s-intro/first-pod");
    await user.click(await screen.findByRole("button", { name: /Show hint 1 of 2/ }));
    await screen.findByText("1 of 2 hints used");
    first.unmount();
    renderRoute("/learn/k8s-intro/first-pod");
    expect(await screen.findByText("Pod")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Show hint 2 of 2/ })).toBeInTheDocument();
  });

  it("shows the provided files read-only", async () => {
    judge();
    const user = userEvent.setup();
    renderRoute("/learn/k8s-intro/first-pod");
    await screen.findByRole("textbox", { name: "Edit pod.yaml" });
    await user.click(screen.getByRole("tab", { name: "web.yaml (provided)" }));
    const provided = await screen.findByRole("textbox", { name: "Edit web.yaml" });
    expect(provided).toHaveValue(web);
    expect(provided).toHaveAttribute("readonly");
  });

  it("keeps an unsent draft in the browser", async () => {
    judge();
    const user = userEvent.setup();
    const first = renderRoute("/learn/k8s-intro/first-pod");
    await type(user, "draft");
    first.unmount();
    renderRoute("/learn/k8s-intro/first-pod");
    expect(await screen.findByRole("textbox", { name: "Edit pod.yaml" })).toHaveValue("draft");
  });
});
