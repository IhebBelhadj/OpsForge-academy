import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Lightbulb, Loader2, Lock, Minus, Play, RotateCcw, Send, X } from "lucide-react";
import { type ReactNode, useState } from "react";

import { actions, type ChallengeOutcome, type Item, keys, ProblemError, queries } from "@/api/client";
import type { components } from "@/api/schema";
import { awaitOperation } from "@/api/events";
import { DifficultyLabel } from "@/components/difficulty";
import { Button } from "@/components/ui/button";
import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from "@/components/ui/resizable";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { EditorSurface, FileTabs } from "@/features/editor";
import { Markdown } from "@/features/lecture";
import { useIsMobile } from "@/hooks/use-mobile";
import { duration } from "@/lib/format";
import { cn } from "@/lib/utils";

import { SubmissionTable, verdicts } from "./code-challenge-view";

type Challenge = NonNullable<Item["challenge"]>;
type TestResult = components["schemas"]["TestResult"];

/** The learner's unsent files, per challenge and file, kept in this browser (the code view's key pattern). */
function draftKey(item: Item, file: string) {
  return `academy.code.${item.course}.${item.id}.${file}`;
}
function loadDraft(item: Item, file: string): string | undefined {
  try {
    return localStorage.getItem(draftKey(item, file)) ?? undefined;
  } catch {
    return undefined;
  }
}
function saveDraft(item: Item, file: string, text: string | undefined) {
  try {
    if (text === undefined) localStorage.removeItem(draftKey(item, file));
    else localStorage.setItem(draftKey(item, file), text);
  } catch {
    // private window or blocked storage: the draft lives as long as the page
  }
}

/** A manifest challenge in the player (design.md §5b, LeetCode's problem screen): the statement, solution and
 * submissions left; the manifests right (the challenge's provided files read-only beside them), the tests and the
 * result below. Run = a server dry run of each file, Submit = apply in a sandbox of its own and run the tests; both
 * judged on the lab. */
export function ManifestChallengeView({
  item,
  challenge,
  number,
  next,
}: {
  item: Item;
  challenge: Challenge;
  number: string;
  next?: ReactNode;
}) {
  const mobile = useIsMobile();
  const client = useQueryClient();
  const provided = Object.keys(challenge.provided).sort();
  const [files, setFiles] = useState<Record<string, string>>(() =>
    Object.fromEntries(challenge.files.map((f) => [f, loadDraft(item, f) ?? challenge.starter[f] ?? ""])),
  );
  const [active, setActive] = useState(challenge.files[0] ?? "");
  const [pane, setPane] = useState("cases");
  const [left, setLeft] = useState("description");
  const [outcome, setOutcome] = useState<{ kind: "run" | "submit"; result: ChallengeOutcome }>();
  const [problem, setProblem] = useState<string>();
  const [hints, setHints] = useState<string[]>(challenge.hints_opened);
  const dirty = new Set(challenge.files.filter((f) => files[f] !== (challenge.starter[f] ?? "")));
  const readOnly = !(active in files);

  const submissions = useQuery(queries.submissions(item.course, item.id));
  const accepted = (submissions.data ?? []).some((s) => s.verdict === "accepted");
  const solution = useQuery({ ...queries.solution(item.course, item.id), enabled: accepted });

  const judge = useMutation({
    mutationFn: async (kind: "run" | "submit") => {
      const call = kind === "run" ? actions.runManifest : actions.submitManifest;
      const op = await awaitOperation(await call({ course: item.course, item: item.id, files }));
      if (op.status === "failed" || !op.result) throw new Error(op.error ?? "the judge failed");
      return { kind, result: op.result as ChallengeOutcome };
    },
    onMutate: () => {
      setPane("result");
      setProblem(undefined);
    },
    onSuccess: (o) => {
      setOutcome(o);
      if (o.kind === "submit") {
        void client.invalidateQueries({ queryKey: keys.submissions(item.course, item.id) });
        void client.invalidateQueries({ queryKey: keys.course(item.course) });
      }
    },
    onError: (err) => {
      setProblem(err instanceof ProblemError ? (err.problem.detail ?? err.problem.title) : String(err));
    },
  });

  const hint = useMutation({
    mutationFn: () => actions.openChallengeHint({ course: item.course, item: item.id }),
    onSuccess: (h) => {
      setHints((list) => [...list.slice(0, h.index), h.hint]);
    },
  });

  function edit(file: string, value: string) {
    if (!(file in files)) return;
    setFiles((f) => ({ ...f, [file]: value }));
    saveDraft(item, file, value === (challenge.starter[file] ?? "") ? undefined : value);
  }

  function reset() {
    for (const f of challenge.files) saveDraft(item, f, undefined);
    setFiles(Object.fromEntries(challenge.files.map((f) => [f, challenge.starter[f] ?? ""])));
  }

  const description = (
    <Tabs value={left} onValueChange={setLeft} className="flex h-full flex-col gap-0 bg-surface">
      <TabsList variant="line" className="h-10 w-full justify-start rounded-none border-b border-rule bg-enamel px-1">
        <TabsTrigger value="description" className="flex-none">
          Description
        </TabsTrigger>
        <TabsTrigger value="solution" className="flex-none">
          {accepted ? null : <Lock aria-hidden />} Solution
        </TabsTrigger>
        <TabsTrigger value="submissions" className="flex-none">
          Submissions ({submissions.data?.length ?? 0})
        </TabsTrigger>
      </TabsList>
      <TabsContent value="description" className="min-h-0 overflow-auto p-5 sm:p-6">
        <p className="text-ink-soft">
          Challenge {number}, {duration(item.minutes)}
        </p>
        <h1 id="item-title" className="mt-1 text-2xl font-semibold tracking-[-0.01em]">
          {item.title}
        </h1>
        <p className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
          <DifficultyLabel level={challenge.difficulty} />
          <span className="text-ink-soft">{challenge.xp} XP</span>
          <span className="text-ink-soft">Ready within {challenge.time_limit_s} s</span>
        </p>
        <Markdown className="mt-5">{challenge.statement}</Markdown>
        <h2 className="mt-6 font-semibold">What the tests check</h2>
        <ol className="mt-2 list-decimal space-y-1 pl-6">
          {challenge.tests.map((t) => (
            <li key={t}>{t}</li>
          ))}
        </ol>
        {provided.length > 0 ? (
          <p className="mt-4 text-sm text-ink-soft">
            Already in the namespace before yours: {provided.join(", ")} (open {provided.length > 1 ? "them" : "it"}{" "}
            beside your files).
          </p>
        ) : null}
        <h2 className="mt-6 font-semibold">Constraints</h2>
        <ul className="mt-2 list-disc space-y-1 pl-6 text-ink-soft">
          <li>Your files are applied into a namespace of their own, deleted afterwards; leave the namespace out.</li>
          <li>Namespaced objects only, Services of type ClusterIP; Pod Security baseline.</li>
          <li>A namespace quota caps CPU and memory; containers without requests get small defaults.</li>
        </ul>
        {challenge.hints > 0 ? (
          <div className="mt-6">
            <h2 className="font-semibold">Hints</h2>
            {hints.length > 0 ? (
              <>
                <p className="mt-1 text-sm text-ink-soft">
                  {hints.length} of {challenge.hints} hints used
                </p>
                <ol className="mt-2 space-y-2">
                  {hints.map((h, i) => (
                    <li key={i} className="rounded-md border border-rule bg-enamel/40 px-3 py-2">
                      <Markdown variant="compact">{h}</Markdown>
                    </li>
                  ))}
                </ol>
              </>
            ) : null}
            {hints.length < challenge.hints ? (
              <Button
                variant="outline"
                size="sm"
                className="mt-3"
                disabled={hint.isPending}
                onClick={() => {
                  hint.mutate();
                }}
              >
                <Lightbulb aria-hidden /> Show hint {hints.length + 1} of {challenge.hints} (costs XP)
              </Button>
            ) : null}
          </div>
        ) : null}
      </TabsContent>
      <TabsContent value="solution" className="min-h-0 overflow-auto p-5 sm:p-6">
        {accepted && solution.data ? (
          <div className="space-y-4">
            {Object.entries(solution.data).map(([name, text]) => (
              <div key={name}>
                <p className="font-mono text-sm font-semibold">{name}</p>
                <pre className="mt-2 overflow-x-auto rounded-md bg-term-bg p-4 font-mono text-xs leading-5 text-term-fg">
                  {text}
                </pre>
              </div>
            ))}
          </div>
        ) : (
          <div className="grid place-items-center gap-3 rounded-md border border-dashed border-control p-8 text-center">
            <Lock aria-hidden className="size-6 text-ink-soft" />
            <p className="font-semibold">Opens once a submission is accepted</p>
            <p className="max-w-[40ch] text-sm text-ink-soft">Then compare the reference manifests with yours.</p>
          </div>
        )}
      </TabsContent>
      <TabsContent value="submissions" className="min-h-0 overflow-auto">
        <SubmissionTable rows={submissions.data ?? []} />
      </TabsContent>
    </Tabs>
  );

  const editor = (
    <div className="flex h-full flex-col">
      <FileTabs
        files={[...challenge.files, ...provided]}
        active={active}
        dirty={dirty}
        provided={new Set(provided)}
        onPick={setActive}
      >
        <span>YAML</span>
        <Button variant="ghost" size="xs" onClick={reset} disabled={dirty.size === 0}>
          <RotateCcw aria-hidden /> Reset to starter
        </Button>
      </FileTabs>
      <EditorSurface
        path={active}
        text={readOnly ? (challenge.provided[active] ?? "") : (files[active] ?? "")}
        open={[active]}
        vim={false}
        vimStatus={null}
        readOnly={readOnly}
        onEdit={edit}
        onSave={() => {
          judge.mutate("run");
        }}
        className="flex-1"
      />
    </div>
  );

  const busy = judge.isPending ? judge.variables : null;
  const results = (
    <Tabs value={pane} onValueChange={setPane} className="flex h-full flex-col gap-0 bg-surface">
      <div className="flex items-center justify-between border-b border-rule bg-enamel pr-2">
        <TabsList variant="line" className="h-10 rounded-none bg-transparent px-1">
          <TabsTrigger value="cases">Tests</TabsTrigger>
          <TabsTrigger value="result">Result</TabsTrigger>
        </TabsList>
        <span className="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            className="bg-surface"
            disabled={busy !== null}
            onClick={() => {
              judge.mutate("run");
            }}
          >
            {busy === "run" ? (
              <Loader2 aria-hidden className="animate-spin motion-reduce:animate-none" />
            ) : (
              <Play aria-hidden />
            )}
            Run
          </Button>
          <Button
            size="sm"
            disabled={busy !== null}
            onClick={() => {
              judge.mutate("submit");
            }}
          >
            {busy === "submit" ? (
              <Loader2 aria-hidden className="animate-spin motion-reduce:animate-none" />
            ) : (
              <Send aria-hidden />
            )}
            Submit
          </Button>
        </span>
      </div>
      <TabsContent value="cases" className="min-h-0 overflow-auto p-4">
        <ol className="space-y-2">
          {challenge.tests.map((t, i) => (
            <li key={t} className="rounded-md border border-rule bg-enamel/40 px-3 py-2 text-sm">
              <span className="font-semibold">Test {i + 1}</span> <span className="text-ink-soft">{t}</span>
            </li>
          ))}
        </ol>
      </TabsContent>
      <TabsContent value="result" className="min-h-0 overflow-auto p-4" aria-live="polite">
        {busy ? (
          <p className="flex items-center gap-2 text-ink-soft">
            <Loader2 aria-hidden className="size-4 animate-spin motion-reduce:animate-none" />
            {busy === "run"
              ? "Checking each file with the API server (a dry run)…"
              : "Applying into a namespace of its own and running the tests…"}
          </p>
        ) : problem ? (
          <p className="text-red">{problem}</p>
        ) : !outcome ? (
          <p className="text-ink-soft">
            Run checks your files with the API server without creating anything. Submit applies them and runs the tests.
          </p>
        ) : outcome.kind === "run" ? (
          <DryRun outcome={outcome.result} />
        ) : (
          <Verdict outcome={outcome.result} next={next} />
        )}
      </TabsContent>
    </Tabs>
  );

  return (
    <section aria-labelledby="item-title" className="h-full">
      <ResizablePanelGroup orientation={mobile ? "vertical" : "horizontal"} className="h-full">
        <ResizablePanel defaultSize="42%" minSize="25%">
          {description}
        </ResizablePanel>
        <ResizableHandle withHandle className="bg-rule" />
        <ResizablePanel defaultSize="58%" minSize="30%">
          <ResizablePanelGroup orientation="vertical">
            <ResizablePanel defaultSize="60%" minSize="25%">
              {editor}
            </ResizablePanel>
            <ResizableHandle withHandle className="bg-rule" />
            <ResizablePanel defaultSize="40%" minSize="15%">
              {results}
            </ResizablePanel>
          </ResizablePanelGroup>
        </ResizablePanel>
      </ResizablePanelGroup>
    </section>
  );
}

/** A run: each file's dry run, kubectl's words below its name. */
function DryRun({ outcome }: { outcome: ChallengeOutcome }) {
  if (outcome.verdict === "error") return <p className="text-red">{outcome.error ?? "Not judged"}</p>;
  const ok = outcome.verdict === "accepted";
  return (
    <div>
      <p className={cn("text-lg font-semibold", ok ? "text-green" : "text-red")}>
        {ok ? "Valid manifest" : "Invalid manifest"}
      </p>
      <ul className="mt-2 space-y-3">
        {(outcome.files ?? []).map((f) => (
          <li key={f.name}>
            <p className="flex items-center gap-2 font-mono text-sm">
              {f.ok ? (
                <Check aria-label="Valid" className="size-4 text-green" strokeWidth={3} />
              ) : (
                <X aria-label="Invalid" className="size-4 text-red" strokeWidth={3} />
              )}
              {f.name}
            </p>
            {f.output ? (
              <pre className="mt-1 overflow-x-auto rounded-md bg-term-bg p-3 font-mono text-xs leading-5 whitespace-pre-wrap text-term-fg">
                {f.output}
              </pre>
            ) : null}
          </li>
        ))}
      </ul>
    </div>
  );
}

const testIcon: Record<TestResult["status"], ReactNode> = {
  passed: <Check aria-label="Passed" className="mt-0.5 size-4 shrink-0 text-green" strokeWidth={3} />,
  failed: <X aria-label="Failed" className="mt-0.5 size-4 shrink-0 text-red" strokeWidth={3} />,
  not_run: <Minus aria-label="Not run" className="mt-0.5 size-4 shrink-0 text-ink-soft" strokeWidth={3} />,
};

/** A submission's verdict: each test, what the failed one measured, and kubectl's words or the namespace's state. */
function Verdict({ outcome, next }: { outcome: ChallengeOutcome; next?: ReactNode }) {
  const good = outcome.verdict === "accepted";
  return (
    <div>
      <p className={cn("flex items-baseline gap-3 text-xl font-semibold", good ? "text-green" : "text-red")}>
        <span>{verdicts[outcome.verdict].label}</span>
        {outcome.verdict === "error" ? (
          <span className="text-sm font-normal text-ink-soft">{outcome.error}</span>
        ) : good ? (
          <span className="text-sm font-normal text-ink-soft">Ready in {outcome.seconds} s</span>
        ) : null}
      </p>
      {good && outcome.xp > 0 ? <p className="mt-1 text-sm">+{outcome.xp} XP</p> : null}
      <ol className="mt-3 space-y-1.5">
        {(outcome.tests ?? []).map((t) => (
          <li key={t.name} className="flex gap-2 text-sm">
            {testIcon[t.status]}
            <div>
              <span className={cn(t.status === "not_run" && "text-ink-soft")}>{t.name}</span>
              {(t.expectations ?? [])
                .filter((e) => !e.passed)
                .map((e) => (
                  <span key={e.metric} className="block font-mono text-xs text-red">
                    {e.checked ? `${e.metric} ${e.want}, got ${String(e.got)}` : `${e.metric} ${e.want}, not measured`}
                  </span>
                ))}
            </div>
          </li>
        ))}
      </ol>
      {outcome.output ? (
        <>
          <p className="mt-4 text-sm font-semibold">
            {outcome.verdict === "invalid_manifest" ? "kubectl" : "The namespace"}
          </p>
          <pre className="mt-1 max-h-64 overflow-auto rounded-md bg-term-bg p-3 font-mono text-xs leading-5 text-term-fg">
            {outcome.output}
          </pre>
        </>
      ) : null}
      {good ? <div className="mt-4 flex gap-3">{next}</div> : null}
    </div>
  );
}
