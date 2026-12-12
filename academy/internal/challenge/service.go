package challenge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/catalog"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/lab"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/operations"
	"github.com/IhebBelhadj/opsforge-academy/academy/internal/platform"
)

// History event kinds.
const (
	KindSubmitted = "challenge.submitted"
	KindAccepted  = "challenge.accepted"
)

// Operation kinds.
const (
	OpRun    = "challenge.run"
	OpSubmit = "challenge.submit"
)

// SandboxExpiry is how long OpsForge keeps a judging sandbox Academy lost (seconds): it deletes each one itself.
const SandboxExpiry = 600

// Service runs and submits code, and lists submissions.
type Service struct {
	repo      Repo
	content   Content
	sandboxes Sandboxes
	ops       Operations
	events    Publisher
	clock     platform.Clock

	mu      sync.Mutex
	judging map[int64]bool // learners with a run or a submission being judged: one each at a time
}

// NewService judges on sandboxes and reads challenges through content.
func NewService(repo Repo, content Content, sandboxes Sandboxes, ops Operations, events Publisher,
	clock platform.Clock) *Service {
	return &Service{repo: repo, content: content, sandboxes: sandboxes, ops: ops, events: events, clock: clock,
		judging: map[int64]bool{}}
}

// Outcome is a run's or a submission's operation result: the verdict, and the submission it recorded (submissions
// that OpsForge could not judge are not recorded).
type Outcome struct {
	Result
	Submission *int64 `json:"submission,omitempty"`
	XP         int    `json:"xp"`
}

// anyDef reads a challenge item of either kind (ErrNotACodeChallenge: the item is no challenge).
func (s *Service) anyDef(ctx context.Context, course, item string) (catalog.ItemRef, Def, error) {
	ref, e, err := s.content.Content(ctx, course, item)
	if err != nil {
		return ref, Def{}, err
	}
	if ref.Type != catalog.ItemChallenge {
		return ref, Def{}, ErrNotACodeChallenge
	}
	d, err := Decode(e.Doc)
	d.PackID = e.PackID
	return ref, d, err
}

// def reads a coding challenge item (ErrWrongKind for a manifest challenge).
func (s *Service) def(ctx context.Context, course, item string) (catalog.ItemRef, Def, error) {
	ref, d, err := s.anyDef(ctx, course, item)
	if err == nil && d.IsManifest() {
		return ref, d, ErrWrongKind
	}
	return ref, d, err
}

// manifestDef reads a manifest challenge item (ErrWrongKind for a coding challenge).
func (s *Service) manifestDef(ctx context.Context, course, item string) (catalog.ItemRef, Def, error) {
	ref, d, err := s.anyDef(ctx, course, item)
	if err == nil && !d.IsManifest() {
		return ref, d, ErrWrongKind
	}
	return ref, d, err
}

// Run judges code on the challenge's sample cases (202: the operation's result is an Outcome).
func (s *Service) Run(ctx context.Context, user int64, course, item, language, code string) (operations.Operation,
	error) {
	return s.start(ctx, user, course, item, language, code, false)
}

// Submit judges code on every case and records the submission (202: the operation's result is an Outcome).
func (s *Service) Submit(ctx context.Context, user int64, course, item, language, code string) (operations.Operation,
	error) {
	return s.start(ctx, user, course, item, language, code, true)
}

func (s *Service) start(ctx context.Context, user int64, course, item, language, code string, submit bool) (
	operations.Operation, error) {
	ref, d, err := s.def(ctx, course, item)
	if err != nil {
		return operations.Operation{}, err
	}
	lang, err := d.Language(language)
	if err != nil {
		return operations.Operation{}, err
	}
	if len(code) > MaxCode {
		return operations.Operation{}, fmt.Errorf("%w: at most %d KiB", ErrCodeTooLarge, MaxCode/1024)
	}
	cases, kind := d.Cases, OpSubmit
	if !submit {
		cases, kind = d.Cases[:min(d.Samples, len(d.Cases))], OpRun
	}
	files, err := Files(d, lang, code, cases)
	if err != nil {
		return operations.Operation{}, err
	}
	steps, err := Steps(lang, d)
	if err != nil {
		return operations.Operation{}, err
	}
	release, err := s.claim(user)
	if err != nil {
		return operations.Operation{}, err
	}
	pending, err := s.sandboxes.Create(ctx, lab.SandboxRequest{
		Kind: "challenge", Label: fmt.Sprintf("challenge %s/%s, %s, user %d", course, item, language, user),
		Requires:  lab.Requires{Needs: []string{"k3s"}, Runtimes: []string{lang.Runtime}},
		Namespace: true, Files: files, ExpiresAfter: SandboxExpiry,
	})
	if err != nil {
		release()
		return operations.Operation{}, refusal(err)
	}
	return s.operate(ctx, user, kind, course, ref, d, pending, submit, release, Submission{Language: language, Code: code},
		func(ctx context.Context) Result {
			res := s.judge(ctx, d, cases, pending, steps, submit)
			res.Language = language
			return res
		})
}

// operate runs judge as the operation of a run or a submission (the sandbox pending), records a judged submission
// (sub: what was submitted) and deletes the sandbox when the operation cannot start.
func (s *Service) operate(ctx context.Context, user int64, kind, course string, ref catalog.ItemRef, d Def,
	pending lab.Pending, submit bool, release func(), sub Submission, judge func(ctx context.Context) Result) (
	operations.Operation, error) {
	item := ref.ID
	op, err := s.ops.Start(ctx, user, kind, course+"/"+item, func(ctx context.Context) (any, error) {
		defer release()
		res := judge(ctx)
		out := Outcome{Result: res}
		if !submit || res.Verdict == Error {
			return out, nil
		}
		sub.UserID, sub.Course, sub.Item, sub.Hash = user, course, item, ref.Hash
		rec, err := s.record(ctx, sub, d, res)
		if err != nil {
			return nil, err
		}
		out.Submission, out.XP = &rec.ID, rec.XP
		return out, nil
	})
	if err != nil {
		release()
		_, _ = s.sandboxes.Delete(context.WithoutCancel(ctx), pending.Sandbox)
		return operations.Operation{}, err
	}
	return op, nil
}

// claim marks user's run or submission as being judged until release (ErrBusy while another is): each one holds a
// sandbox on the shared lab.
func (s *Service) claim(user int64) (release func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.judging[user] {
		return nil, fmt.Errorf("%w: your previous run or submission is still being judged", ErrBusy)
	}
	s.judging[user] = true
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			delete(s.judging, user)
		})
	}, nil
}

// RunFiles checks a manifest challenge's files with a server dry run each (202: the operation's result is an
// Outcome with Files). Nothing is recorded.
func (s *Service) RunFiles(ctx context.Context, user int64, course, item string, files map[string]string) (
	operations.Operation, error) {
	return s.startManifest(ctx, user, course, item, files, false)
}

// SubmitFiles applies a manifest challenge's files, waits until they are ready and runs the tests; the submission is
// recorded (202: the operation's result is an Outcome with Tests).
func (s *Service) SubmitFiles(ctx context.Context, user int64, course, item string, files map[string]string) (
	operations.Operation, error) {
	return s.startManifest(ctx, user, course, item, files, true)
}

func (s *Service) startManifest(ctx context.Context, user int64, course, item string, files map[string]string,
	submit bool) (operations.Operation, error) {
	ref, d, err := s.manifestDef(ctx, course, item)
	if err != nil {
		return operations.Operation{}, err
	}
	if err := Guard(d, files); err != nil {
		return operations.Operation{}, err
	}
	workspace := map[string]string{}
	maps.Copy(workspace, d.Provided)
	maps.Copy(workspace, files)
	needs := d.Needs
	if len(needs) == 0 {
		needs = []string{"k3s"}
	}
	kind := OpRun
	if submit {
		kind = OpSubmit
	}
	release, err := s.claim(user)
	if err != nil {
		return operations.Operation{}, err
	}
	pending, err := s.sandboxes.Create(ctx, lab.SandboxRequest{
		Kind: "challenge", Label: fmt.Sprintf("challenge %s/%s, manifests, user %d", course, item, user),
		Requires: lab.Requires{Needs: needs}, Namespace: true, Files: workspace, ExpiresAfter: SandboxExpiry,
		Setup: append(CapSteps(), d.Setup...),
	})
	if err != nil {
		release()
		return operations.Operation{}, refusal(err)
	}
	return s.operate(ctx, user, kind, course, ref, d, pending, submit, release, Submission{Language: LanguageYAML, Files: files},
		func(ctx context.Context) Result { return s.judgeManifest(ctx, d, pending, submit) })
}

// judgeManifest waits for the sandbox, dry-runs (a run) or applies and tests (a submission), and deletes it.
func (s *Service) judgeManifest(ctx context.Context, d Def, p lab.Pending, submit bool) Result {
	defer func() { _, _ = s.sandboxes.Delete(context.WithoutCancel(ctx), p.Sandbox) }()
	failure := func(msg string) Result {
		if submit {
			return JudgeSubmit(d, SubmitRun{Failure: msg})
		}
		return JudgeDryRun(d, lab.RunResult{Error: msg})
	}
	sb, err := s.sandboxes.Await(ctx, p)
	switch {
	case err != nil:
		return failure("setting up the sandbox: " + err.Error())
	case sb.Status != lab.SandboxReady:
		msg := "the sandbox could not be set up"
		if sb.Setup != nil && sb.Setup.Error != "" {
			msg += ": " + sb.Setup.Error
		}
		return failure(msg)
	}
	act := func(steps []json.RawMessage) (lab.RunResult, string) {
		out, err := s.sandboxes.Act(ctx, p.Sandbox, steps)
		switch {
		case errors.Is(err, lab.ErrBusy):
			return out, "the lab is busy with other work; try again in a moment"
		case err != nil:
			return out, err.Error()
		}
		return out, out.Error
	}
	if !submit {
		out, msg := act(DryRunSteps(d))
		if msg != "" {
			return failure(msg)
		}
		return JudgeDryRun(d, out)
	}
	var run SubmitRun
	judged := func() Result {
		res := JudgeSubmit(d, run)
		res.Seconds = run.Apply.Metrics["apply.seconds"]
		if run.Ready != nil {
			res.Seconds += run.Ready.Metrics["ready.seconds"]
		}
		return res
	}
	if run.Apply, run.Failure = act(ApplySteps(d)); run.Failure != "" || run.Apply.Metrics["apply.exit"] != 0 {
		return judged()
	}
	ready, msg := act(ReadySteps(d))
	if run.Ready, run.Failure = &ready, msg; msg != "" {
		return judged()
	}
	if ready.Metrics["ready.ok"] != 1 {
		diag, _ := act(DiagnoseSteps())
		run.Diagnose = strings.TrimRight(diag.Outputs["diagnose"], "\n")
		return judged()
	}
	for _, t := range d.Tests {
		if len(t.Action) > 0 {
			if _, msg := act(t.Action); msg != "" {
				run.Failure = msg
				return judged()
			}
		}
		res, err := s.sandboxes.Probe(ctx, p.Sandbox, t.Probe)
		if err != nil {
			run.Failure = err.Error()
			return judged()
		}
		run.Probes = append(run.Probes, res)
		if !res.Passed {
			break
		}
	}
	return judged()
}

// OpenHint opens the next hint of a challenge (from 0) and gives its text; each one opened lowers the first accepted
// submission's XP (HintXP). ErrNoMoreHints once every hint is open.
func (s *Service) OpenHint(ctx context.Context, user int64, course, item string) (int, string, error) {
	_, d, err := s.anyDef(ctx, course, item)
	if err != nil {
		return 0, "", err
	}
	n, err := s.repo.Hints(ctx, user, course, item)
	if err != nil {
		return 0, "", err
	}
	if n >= len(d.Hints) {
		return 0, "", ErrNoMoreHints
	}
	if err := s.repo.OpenHint(ctx, user, course, item, n, s.clock.Now()); err != nil {
		return 0, "", err
	}
	return n, d.Hints[n], nil
}

// HintsOpened are the hints of a challenge user opened, in order (the texts: opened, they are earned).
func (s *Service) HintsOpened(ctx context.Context, user int64, course, item string) ([]string, error) {
	_, d, err := s.anyDef(ctx, course, item)
	if err != nil {
		return nil, err
	}
	n, err := s.repo.Hints(ctx, user, course, item)
	if err != nil {
		return nil, err
	}
	return slices.Clone(d.Hints[:min(n, len(d.Hints))]), nil
}

// DefaultHintPenalty is the fraction of XP a hint costs when the pack names none (labsession's default).
const DefaultHintPenalty = 0.1

// HintXP is what a pass earns after hints opened: labs' rule (labsession.PassXP, Phase 10's pass_xp): each hint
// costs penalty of the XP, never below half, rounded half to even.
func HintXP(xp, hints int, penalty float64) int {
	return int(math.RoundToEven(float64(xp) * math.Max(0.5, 1-penalty*float64(hints))))
}

// penalty is the hint penalty of the challenge's pack (the default when it has none or cannot be read).
func (s *Service) penalty(ctx context.Context, d Def) float64 {
	if d.PackID == "" {
		return DefaultHintPenalty
	}
	e, err := s.content.Entry(ctx, catalog.KindPack, d.PackID)
	if err != nil {
		return DefaultHintPenalty
	}
	var p struct {
		HintPenalty *float64 `json:"hint_penalty"`
	}
	if json.Unmarshal(e.Doc, &p) != nil || p.HintPenalty == nil {
		return DefaultHintPenalty
	}
	return *p.HintPenalty
}

// refusal maps OpsForge's refusal to create a sandbox to the module's errors.
func refusal(err error) error {
	var unmet *lab.UnmetError
	switch {
	case errors.As(err, &unmet):
		return fmt.Errorf("%w: %s", ErrUnavailable, strings.Join(unmet.Unmet, "; "))
	case errors.Is(err, lab.ErrBusy):
		return ErrBusy
	case errors.Is(err, lab.ErrLabDown):
		return ErrLabDown
	case errors.Is(err, lab.ErrOffline):
		return ErrOffline
	}
	return err
}

// judge waits for the sandbox, runs the judge in it, deletes it and compares the results.
func (s *Service) judge(ctx context.Context, d Def, cases []Case, p lab.Pending, steps []json.RawMessage,
	submit bool) Result {
	defer func() { _, _ = s.sandboxes.Delete(ctx, p.Sandbox) }()
	run := Run{StopAtFirstFail: submit}
	sb, err := s.sandboxes.Await(ctx, p)
	switch {
	case err != nil:
		run.Failure = "setting up the sandbox: " + err.Error()
	case sb.Status != lab.SandboxReady:
		run.Failure = "the sandbox could not be set up"
		if sb.Setup != nil && sb.Setup.Error != "" {
			run.Failure += ": " + sb.Setup.Error
		}
	}
	if run.Failure != "" {
		return Judge(d, cases, run)
	}
	out, err := s.sandboxes.Act(ctx, p.Sandbox, steps)
	switch {
	case errors.Is(err, lab.ErrBusy):
		run.Failure = "the lab is busy with other work; try again in a moment"
	case err != nil:
		run.Failure = err.Error()
	case out.Error != "":
		run.Failure = out.Error
	default:
		m := out.Metrics
		run.Exit, run.Seconds = m["judge.exit"], m["judge.seconds"]
		run.TimedOut, run.OOM = m["judge.timed_out"] == 1, m["judge.oom"] == 1
		run.Output = out.Outputs["judge"]
	}
	return Judge(d, cases, run)
}

// record stores a judged submission (the challenge's XP, less its hints, on the first accepted one) and tells the
// history. sub holds who submitted what to which item.
func (s *Service) record(ctx context.Context, sub Submission, d Def, res Result) (Submission, error) {
	sub.Verdict, sub.Passed, sub.Total, sub.Seconds, sub.Result = res.Verdict, res.Passed, res.Total, res.Seconds, res
	sub.SubmittedAt = s.clock.Now()
	language, user := sub.Language, sub.UserID
	if res.Verdict == Accepted {
		accepted, err := s.repo.Accepted(ctx, user)
		if err != nil {
			return sub, err
		}
		hints, err := s.repo.Hints(ctx, user, sub.Course, sub.Item)
		if err != nil {
			return sub, err
		}
		sub.XP = HintXP(d.XP, hints, s.penalty(ctx, d))
		for _, a := range accepted {
			if a.Course == sub.Course && a.Item == sub.Item {
				sub.XP = 0
				break
			}
		}
	}
	var err error
	if sub.ID, err = s.repo.Create(ctx, sub); err != nil {
		return sub, err
	}
	kind := KindSubmitted
	if res.Verdict == Accepted {
		kind = KindAccepted
	}
	data, _ := json.Marshal(map[string]any{"submission": sub.ID, "language": language, "verdict": res.Verdict,
		"passed": res.Passed, "total": res.Total, "xp": sub.XP, "content_hash": sub.Hash})
	_, err = s.events.Publish(ctx, platform.Event{UserID: user, Kind: kind, Subject: sub.Course + "/" + sub.Item,
		Data: data, At: sub.SubmittedAt})
	return sub, err
}

// Submissions are user's submissions to a challenge, newest first.
func (s *Service) Submissions(ctx context.Context, user int64, course, item string) ([]Submission, error) {
	if _, _, err := s.anyDef(ctx, course, item); err != nil {
		return nil, err
	}
	return s.repo.Submissions(ctx, user, course, item)
}

// Solution is the reference solution per language, once user has an accepted submission.
func (s *Service) Solution(ctx context.Context, user int64, course, item string) (map[string]string, error) {
	_, d, err := s.anyDef(ctx, course, item)
	if err != nil {
		return nil, err
	}
	subs, err := s.repo.Submissions(ctx, user, course, item)
	if err != nil {
		return nil, err
	}
	for _, sub := range subs {
		if sub.Verdict == Accepted && d.IsManifest() {
			return maps.Clone(d.Solution), nil
		}
		if sub.Verdict == Accepted {
			out := map[string]string{}
			for _, name := range d.Languages {
				out[name] = d.Solution[Languages[name].File]
			}
			return out, nil
		}
	}
	return nil, ErrSolutionLocked
}

// Accepted are user's accepted submissions, oldest first (completions and XP).
func (s *Service) Accepted(ctx context.Context, user int64) ([]Submission, error) {
	return s.repo.Accepted(ctx, user)
}
