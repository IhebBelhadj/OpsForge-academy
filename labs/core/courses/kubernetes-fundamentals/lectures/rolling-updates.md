---
title: Rolling updates
minutes: 9
resources:
  - { title: "Kubernetes docs: Updating a Deployment", url: "https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#updating-a-deployment" }
  - { title: "kubectl reference: rollout", url: "https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/" }
---
Change anything in a Deployment's pod template (the image, an environment variable, a label) and it **rolls out**
a new version: it makes a new ReplicaSet for the new template and moves pods over to it a few at a time, while the
old ReplicaSet shrinks. The application keeps serving throughout.

```bash
opsforge kubectl set image deployment/web web=traefik/whoami:v1.11.0
opsforge kubectl rollout status deployment/web
```

`rollout status` waits and reports until the rollout has finished, or says why it has not.

## How fast: maxSurge and maxUnavailable

Two numbers under `spec.strategy.rollingUpdate` bound the rollout:

- **`maxSurge`**: how many pods *above* the desired count may exist during the rollout (default 25 %).
- **`maxUnavailable`**: how many pods *below* it may be unavailable (default 25 %).

Percentages are of `replicas`; `maxSurge` rounds **up** and `maxUnavailable` rounds **down**. With 4 replicas and
the defaults, the rollout may run 5 pods and must keep 3 available. With 3 replicas, 25 % rounds to 1 extra pod and
0 unavailable: a new pod must be ready before an old one goes. `maxUnavailable: 0` with `maxSurge: 1` is the
careful setting: never fewer than `replicas` ready, one new pod at a time.

## History and undo

Each rollout is a **revision**. The old ReplicaSets are kept, scaled to zero (the last 10, `revisionHistoryLimit`),
so going back is just scaling one up again:

```bash
opsforge kubectl rollout history deployment/web
opsforge kubectl rollout undo deployment/web                  # back to the previous revision
opsforge kubectl rollout undo deployment/web --to-revision=2
```

`undo` is a rollout like any other: the old template becomes the newest revision.

## A rollout that cannot finish

When new pods never become ready (an image that does not exist, a crash), the rollout stops making progress: it
never takes down more old pods than `maxUnavailable` allows, so the old version keeps serving. After
`progressDeadlineSeconds` (10 minutes by default) the Deployment's `Progressing` condition turns `False` with the
reason `ProgressDeadlineExceeded`. Kubernetes does not roll back by itself: you do, with `rollout undo`.

> [!NOTE]
> `kubectl rollout pause` and `resume` let you make several changes to a template and roll them out as one.
