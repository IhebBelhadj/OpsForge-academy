package challenge

// Manifest challenges (content-model.md "Challenge"): the learner's files are guarded here, then applied in a
// sandbox of their own on OpsForge: Run = a server dry run per file, Submit = apply, wait until ready, then each
// test's action and probe. The judges turn what OpsForge reported into a Result.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/IhebBelhadj/opsforge-academy/academy/internal/lab"
)

// ErrInvalidManifest is a learner's file the grader refuses before any sandbox (Guard) or that kubectl refused.
var ErrInvalidManifest = errors.New("the manifest cannot be accepted")

// MaxManifestFile is the largest learner file accepted (bytes).
const MaxManifestFile = 64 * 1024

// Cap is the name of the LimitRange and ResourceQuota the grader puts in every challenge namespace.
const Cap = "academy-cap"

// allowedKinds are the namespaced kinds a learner may apply (no Ingress: the shared controller is for later courses).
var allowedKinds = map[string]bool{
	"Pod": true, "Deployment": true, "ReplicaSet": true, "StatefulSet": true, "DaemonSet": true, "Job": true,
	"CronJob": true, "Service": true, "ConfigMap": true, "Secret": true, "PersistentVolumeClaim": true,
	"ServiceAccount": true, "Role": true, "RoleBinding": true, "NetworkPolicy": true, "PodDisruptionBudget": true,
	"HorizontalPodAutoscaler": true, "LimitRange": true, "ResourceQuota": true,
}

// object is what the guard reads of one YAML document.
type object struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name      string  `yaml:"name"`
		Namespace *string `yaml:"namespace"`
	} `yaml:"metadata"`
	Spec struct {
		Type string `yaml:"type"`
	} `yaml:"spec"`
	RoleRef struct {
		Kind string `yaml:"kind"`
	} `yaml:"roleRef"`
	Subjects []struct {
		Kind      string `yaml:"kind"`
		Namespace string `yaml:"namespace"`
	} `yaml:"subjects"`
}

// objects are a YAML stream's documents (empty ones skipped).
func objects(name, text string) ([]object, error) {
	dec := yaml.NewDecoder(strings.NewReader(text))
	var out []object
	for {
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %s is not YAML: %s", ErrInvalidManifest, name, err.Error())
		}
		if len(node.Content) == 0 || node.Content[0].Kind == yaml.ScalarNode && node.Content[0].Tag == "!!null" {
			continue // an empty document
		}
		if node.Content[0].Kind != yaml.MappingNode {
			return nil, fmt.Errorf("%w: %s: each document is an object (apiVersion, kind, metadata)",
				ErrInvalidManifest, name)
		}
		var o object
		if err := node.Decode(&o); err != nil {
			return nil, fmt.Errorf("%w: %s: %s", ErrInvalidManifest, name, err.Error())
		}
		out = append(out, o)
	}
}

// Guard checks a learner's files before anything runs: only the challenge's files, each within MaxManifestFile and
// holding objects of the allowed kinds, in the sandbox's namespace (none set), ClusterIP Services, RoleBindings to a
// Role of the namespace, nothing named like the cap or a provided object. Errors wrap ErrInvalidManifest.
func Guard(d Def, files map[string]string) error {
	provided := map[string]bool{}
	for _, name := range sortedNames(d.Provided) {
		objs, _ := objects(name, d.Provided[name])
		for _, o := range objs {
			provided[o.Kind+"/"+o.Metadata.Name] = true
		}
	}
	for _, name := range sortedNames(files) {
		if !slices.Contains(d.Files, name) {
			return fmt.Errorf("%w: %s is not a file of this challenge (%s)", ErrInvalidManifest, name,
				strings.Join(d.Files, ", "))
		}
		text := files[name]
		if len(text) > MaxManifestFile {
			return fmt.Errorf("%w: %s is larger than 64 KiB", ErrInvalidManifest, name)
		}
		objs, err := objects(name, text)
		if err != nil {
			return err
		}
		if len(objs) == 0 {
			return fmt.Errorf("%w: no object in %s", ErrInvalidManifest, name)
		}
		for i, o := range objs {
			if err := guardObject(o); err != nil {
				return fmt.Errorf("%w: %s, object %d: %s", ErrInvalidManifest, name, i+1, err.Error())
			}
			if provided[o.Kind+"/"+o.Metadata.Name] {
				return fmt.Errorf("%w: %s: %s %s is provided by the challenge; give yours another name",
					ErrInvalidManifest, name, o.Kind, o.Metadata.Name)
			}
		}
	}
	return nil
}

func guardObject(o object) error {
	switch {
	case o.APIVersion == "":
		return errors.New("apiVersion is missing")
	case o.Kind == "":
		return errors.New("kind is missing")
	case o.Metadata.Name == "":
		return errors.New("metadata.name is missing")
	case !allowedKinds[o.Kind]:
		return fmt.Errorf("kind %s is not allowed in a challenge", o.Kind)
	case o.Metadata.Namespace != nil:
		return errors.New("leave metadata.namespace out: your objects go in the challenge's own namespace")
	case o.Metadata.Name == Cap:
		return fmt.Errorf("the name %s is the grader's", Cap)
	case o.Kind == "Service" && o.Spec.Type != "" && o.Spec.Type != "ClusterIP":
		return fmt.Errorf("Service type %s is not allowed: use ClusterIP (the default)", o.Spec.Type)
	case o.Kind == "RoleBinding" && o.RoleRef.Kind != "Role":
		return errors.New("a RoleBinding here binds a Role of the namespace, not a ClusterRole")
	}
	for _, s := range o.Subjects {
		if s.Namespace != "" {
			return errors.New("leave the subjects' namespace out: they are in the challenge's namespace")
		}
	}
	return nil
}

func sortedNames(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// step is one scenario step as JSON.
func step(name string, kind string, arg map[string]any) json.RawMessage {
	s := map[string]any{kind: arg}
	if name != "" {
		s["name"] = name
	}
	out, _ := json.Marshal(s)
	return out
}

func runStep(name, cmd string) json.RawMessage { return step(name, "run", map[string]any{"cmd": cmd}) }

// quote is a file name in single quotes for bash (author-written names: the schema's paths).
func quote(name string) string { return "'" + strings.ReplaceAll(name, "'", `'\''`) + "'" }

// capManifest is the cap of every challenge namespace: default limits and requests for containers that set none, a
// largest container, and a namespace total (spec: memory 512 Mi of limits).
const capManifest = `apiVersion: v1
kind: LimitRange
metadata:
  name: academy-cap
spec:
  limits:
    - type: Container
      default: {memory: 128Mi, cpu: 250m}
      defaultRequest: {memory: 32Mi, cpu: 25m}
      max:
        memory: 256Mi
---
apiVersion: v1
kind: ResourceQuota
metadata:
  name: academy-cap
spec:
  hard:
    pods: "8"
    limits.memory: 512Mi
    requests.memory: 256Mi
    services: "6"
    persistentvolumeclaims: "2"
`

// CapSteps are the grader's setup before the challenge's own: Pod Security baseline on the namespace, then the cap.
func CapSteps() []json.RawMessage {
	return []json.RawMessage{
		runStep("", "opsforge kubectl label namespace ${ns} pod-security.kubernetes.io/enforce=baseline --overwrite"),
		runStep("", "opsforge kubectl apply -f - <<'ACADEMY_CAP'\n"+capManifest+"ACADEMY_CAP"),
	}
}

// DryRunSteps check each learner file with the API server, without creating anything (dry-<i>, in Files order).
func DryRunSteps(d Def) []json.RawMessage {
	out := make([]json.RawMessage, len(d.Files))
	for i, f := range d.Files {
		out[i] = runStep(fmt.Sprintf("dry-%d", i), "opsforge kubectl apply --dry-run=server -f "+quote(f))
	}
	return out
}

// ApplySteps apply every learner file, in Files order, in one step named apply.
func ApplySteps(d Def) []json.RawMessage {
	args := make([]string, len(d.Files))
	for i, f := range d.Files {
		args[i] = "-f " + quote(f)
	}
	return []json.RawMessage{runStep("apply", "opsforge kubectl apply "+strings.Join(args, " "))}
}

// readyCmd succeeds when every Deployment and StatefulSet has all its replicas ready and updated, every DaemonSet
// its pods ready, and every pod that no Job owns is Ready.
const readyCmd = `set -o pipefail
opsforge kubectl get deployments,statefulsets -o jsonpath='{range .items[*]}{.spec.replicas}|{.status.readyReplicas}|{.status.updatedReplicas}{"\n"}{end}' |
  awk -F'|' 'NF { if ($1+0 != $2+0 || $1+0 != $3+0) bad = 1 } END { exit bad }' &&
opsforge kubectl get daemonsets -o jsonpath='{range .items[*]}{.status.desiredNumberScheduled}|{.status.numberReady}{"\n"}{end}' |
  awk -F'|' 'NF { if ($1+0 != $2+0) bad = 1 } END { exit bad }' &&
opsforge kubectl get pods -o jsonpath='{range .items[*]}{.metadata.ownerReferences[0].kind}|{.status.conditions[?(@.type=="Ready")].status}{"\n"}{end}' |
  awk -F'|' 'NF { if ($1 != "Job" && $2 != "True") bad = 1 } END { exit bad }'`

// ReadySteps wait, at most the challenge's time limit, until what was applied is ready (a wait_until named ready).
func ReadySteps(d Def) []json.RawMessage {
	return []json.RawMessage{step("ready", "wait_until",
		map[string]any{"cmd": readyCmd, "timeout": fmt.Sprintf("%ds", d.TimeLimitS)})}
}

// DiagnoseSteps show what was not ready: the pods and the namespace's last events.
func DiagnoseSteps() []json.RawMessage {
	return []json.RawMessage{runStep("diagnose", "opsforge kubectl get pods -o wide 2>&1; echo; "+
		"opsforge kubectl get events --sort-by=.lastTimestamp 2>&1 | tail -n 20")}
}

// FileResult is one learner file's server dry run.
type FileResult struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Output string `json:"output"`
}

// Test statuses.
const (
	TestPassed = "passed"
	TestFailed = "failed"
	TestNotRun = "not_run"
)

// TestResult is one test's status; Expectations are the failed test's (never its steps).
type TestResult struct {
	Name         string            `json:"name"`
	Status       string            `json:"status"`
	Expectations []lab.Expectation `json:"expectations,omitempty"`
}

// JudgeDryRun is a Run's verdict: accepted when the API server took every file, else invalid_manifest with kubectl's
// words per file.
func JudgeDryRun(d Def, out lab.RunResult) Result {
	res := Result{Total: len(d.Files), Cases: []CaseResult{}}
	if out.Error != "" {
		res.Verdict, res.Error = Error, out.Error
		return res
	}
	for i, f := range d.Files {
		key := fmt.Sprintf("dry-%d", i)
		exit, ran := out.Metrics[key+".exit"]
		fr := FileResult{Name: f, OK: ran && exit == 0, Output: strings.TrimRight(out.Outputs[key], "\n")}
		if fr.OK {
			res.Passed++
		}
		res.Files = append(res.Files, fr)
	}
	res.Verdict = Accepted
	if res.Passed < res.Total {
		res.Verdict = InvalidManifest
	}
	return res
}

// SubmitRun is what a submission's judging reported, as far as it went: the apply, the wait (nil when not reached),
// the diagnosis when not ready, each test's probe in order, or Failure when OpsForge could not judge.
type SubmitRun struct {
	Apply    lab.RunResult
	Ready    *lab.RunResult
	Diagnose string
	Probes   []lab.ProbeResult
	Failure  string
}

// JudgeSubmit is a submission's verdict: the first thing that failed decides.
func JudgeSubmit(d Def, s SubmitRun) Result {
	res := Result{Total: len(d.Tests), Cases: []CaseResult{}, Tests: make([]TestResult, len(d.Tests))}
	for i, t := range d.Tests {
		res.Tests[i] = TestResult{Name: t.Name, Status: TestNotRun}
	}
	fail := func(verdict, msg string) Result {
		res.Verdict, res.Error = verdict, msg
		return res
	}
	switch {
	case s.Failure != "":
		return fail(Error, s.Failure)
	case s.Apply.Error != "":
		return fail(Error, s.Apply.Error)
	case s.Apply.Metrics["apply.exit"] != 0:
		res.Output = strings.TrimRight(s.Apply.Outputs["apply"], "\n")
		return fail(InvalidManifest, "kubectl refused the manifests")
	case s.Ready == nil:
		return fail(Error, "judging stopped before the pods were ready")
	case s.Ready.Error != "":
		return fail(Error, s.Ready.Error)
	case s.Ready.Metrics["ready.ok"] != 1:
		res.Output = s.Diagnose
		return fail(TimeLimitExceeded, fmt.Sprintf("not ready within the time limit (%d s)", d.TimeLimitS))
	}
	for i := range d.Tests {
		if i >= len(s.Probes) {
			return fail(Error, "judging stopped before every test ran")
		}
		p := s.Probes[i]
		if p.Error != "" {
			return fail(Error, p.Error)
		}
		if !p.Passed {
			res.Tests[i].Status, res.Tests[i].Expectations = TestFailed, p.Results
			res.Verdict = WrongAnswer
			return res
		}
		res.Tests[i].Status = TestPassed
		res.Passed++
	}
	res.Verdict = Accepted
	return res
}
