---
title: Reading describe and events
minutes: 8
resources:
  - { title: "Kubernetes docs: Debug pods", url: "https://kubernetes.io/docs/tasks/debug/debug-application/debug-pods/" }
---
When a pod is not `Running`, three commands tell you why, in this order.

## 1. kubectl describe

```bash
opsforge kubectl describe pod typo
```

`describe` prints the object for people: its node, its containers with their **State** and **Last State**, its
conditions, and, at the end, its **Events**. Read it from the bottom up: the events say what happened most recently.

```
    Image:          traefik/whoami:v1.11.99
    State:          Waiting
      Reason:       ImagePullBackOff
...
Events:
  Type     Reason     Age                From               Message
  ----     ------     ----               ----               -------
  Normal   Scheduled  32s                default-scheduler  Successfully assigned lab/typo to c-w1
  Normal   Pulling    13s (x2 over 31s)  kubelet            spec.containers{web}: Pulling image "traefik/whoami:v1.11.99"
  Warning  Failed     12s (x2 over 29s)  kubelet            spec.containers{web}: Failed to pull image
           "traefik/whoami:v1.11.99": ... docker.io/traefik/whoami:v1.11.99: not found
  Warning  Failed     12s (x2 over 29s)  kubelet            spec.containers{web}: Error: ErrImagePull
  Normal   BackOff    28s                kubelet            spec.containers{web}: Back-off pulling image "traefik/whoami:v1.11.99"
```

The pod was scheduled, then the kubelet could not pull its image: the tag does not exist. `(x2 over 31s)` means
the same event happened twice in that time. For a crashing container, **State** or **Last State** shows how it
ended (`Terminated`, `Reason: Error`, an `Exit Code`: 127 when the command does not exist) and the events say
`Back-off restarting failed container`.

## 2. Events

Events are objects too, kept for an hour. To see everything that happened in a namespace, newest last:

```bash
opsforge kubectl get events --sort-by=.lastTimestamp
```

They show what `describe` of one pod does not: a pod that could not be scheduled anywhere, a node that went away,
a controller that could not create a pod.

## 3. Logs

When the container starts and then fails, the answer is in what it printed:

```bash
opsforge kubectl logs crasher
opsforge kubectl logs crasher --previous    # the instance before the current one
opsforge kubectl logs crasher -f            # follow
```

## A checklist

| `STATUS` | Look at |
|---|---|
| `Pending` | events: no node fits (resources, taints, constraints), or a volume is not ready |
| `ErrImagePull` / `ImagePullBackOff` | the image name and tag in the events |
| `CrashLoopBackOff` | `logs` (`--previous` once a new one runs), and the exit code |
| `Init:0/1` | the init container's logs: `logs <pod> -c <init container>` |
| `Running` but not ready | the readiness probe (course 2) |
