---
title: Recreate or rolling, and what ready means
minutes: 6
resources:
  - { title: "Kubernetes docs: Deployment strategy", url: "https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#strategy" }
  - { title: "Kubernetes docs: Liveness, readiness and startup probes", url: "https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/" }
---
A Deployment has two strategies, set in `spec.strategy.type`.

**RollingUpdate** (the default) replaces pods a few at a time, as the last lecture showed. Old and new versions run
side by side for a while, so both must work with the same database and the same clients.

**Recreate** deletes every old pod first, then creates the new ones. There is a gap with nothing serving, but two
versions never run at once. Use it when they cannot: a schema migration the old version would break on, or a
volume only one pod may mount at a time.

```yaml
spec:
  strategy:
    type: Recreate
```

## What "available" means

A rolling update counts **available** pods, and a pod is available when it is **ready**. Without anything else,
a container is ready as soon as it has started: the process exists, though it may still be loading its
configuration, warming a cache or waiting for its database. The rollout then takes down an old pod that was serving
and counts a new one that is not, and requests fail during every rollout.

A **readiness probe** fixes that: the kubelet asks the container (an HTTP request, a TCP connection, a command)
until it answers, and only then marks it ready.

```yaml
containers:
  - name: web
    image: traefik/whoami:v1.11.0
    readinessProbe:
      httpGet: { path: /health, port: 80 }
      periodSeconds: 2
```

The same readiness decides which pods a **Service** sends traffic to (section 5). Course 2 covers probes in depth:
readiness, liveness and startup, and how to choose their timings.

> [!NOTE]
> `minReadySeconds` makes a new pod count as available only after it has stayed ready that long, which catches
> versions that crash a few seconds after starting.
