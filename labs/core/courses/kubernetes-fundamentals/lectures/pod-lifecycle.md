---
title: The pod lifecycle
minutes: 9
resources:
  - { title: "Kubernetes docs: Pod lifecycle", url: "https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/" }
---
A pod goes through a few **phases**, shown in `.status.phase`:

| Phase | Means |
|---|---|
| `Pending` | accepted, but not running yet: waiting for a node, or for its images to be pulled |
| `Running` | on a node, and at least one container has started |
| `Succeeded` | every container exited with 0, and none will be restarted |
| `Failed` | every container stopped, and at least one failed |

Each **container** has its own state too: `Waiting` (with a reason: `ContainerCreating`, `ErrImagePull`,
`ImagePullBackOff`, `CrashLoopBackOff`), `Running`, or `Terminated` (with an exit code and a reason such as
`Completed`, `Error` or `OOMKilled`). The `STATUS` column of `kubectl get pods` shows the most telling of these,
which is why it says `CrashLoopBackOff` though that is not a phase.

## Restart policy

`spec.restartPolicy` tells the kubelet what to do when a container exits:

- `Always` (the default): restart it, whatever the exit code. Right for servers, which should never exit.
- `OnFailure`: restart it only after a non-zero exit. For jobs that must finish.
- `Never`: leave it stopped.

Restarts happen in place, on the same node, in the same pod; `RESTARTS` counts them.

## CrashLoopBackOff

A container that keeps exiting is restarted with a growing delay: 10 seconds, then 20, 40, and so on, up to five
minutes. While it waits, its state is `Waiting` with the reason `CrashLoopBackOff`. The delay resets after the
container has run for ten minutes without trouble.

`CrashLoopBackOff` is not the problem, it is the symptom: the container starts and then exits. The reason is in
its logs, and in the last state of `kubectl describe`:

```bash
opsforge kubectl logs crasher
opsforge kubectl describe pod crasher
```

`logs` shows the latest container's output, even after it exited. Once a new one has started, `logs --previous`
shows the one before it.

## ImagePullBackOff

The other common failure never starts at all: the image cannot be pulled (a wrong name, a tag that does not
exist, a private registry without credentials). The kubelet retries with the same growing delay, and the state
goes from `ErrImagePull` to `ImagePullBackOff`. The pod stays `Pending`.
