---
title: Objects, spec and status
minutes: 8
resources:
  - { title: "Kubernetes docs: Objects in Kubernetes", url: "https://kubernetes.io/docs/concepts/overview/working-with-objects/" }
  - { title: "Kubernetes docs: The Kubernetes API", url: "https://kubernetes.io/docs/concepts/overview/kubernetes-api/" }
---
Everything in a cluster is an **object** stored by the API server: a pod, a Service, a node, a namespace. Every
object, of every kind, has the same four parts. Here is a pod, shortened:

```yaml
apiVersion: v1          # which API, and which version of it
kind: Pod               # which kind of object
metadata:               # who it is: name, namespace, labels, annotations
  name: hello
  namespace: lab
  labels: { app: hello }
spec:                   # what you want (you write it)
  containers:
    - name: web
      image: traefik/whoami:v1.11.0
status:                 # what is true now (the cluster writes it)
  phase: Running
  podIP: 10.42.1.23
```

`spec` and `status` are the desired-state loop from the last section, written down: you never set `status`, and
controllers spend their lives making it match `spec`.

## API groups and versions

`apiVersion` names a **group** and a **version**. The original kinds (Pod, Service, ConfigMap, Namespace) are in the
core group, written as just `v1`. Newer ones live in named groups: Deployments are `apps/v1`, Jobs `batch/v1`,
Ingresses `networking.k8s.io/v1`. A version starts as `v1alpha1`, becomes `v1beta1`, and is stable at `v1`.
`opsforge kubectl api-resources` lists every kind with its group and version.

## kubectl explain

You do not need to remember every field. The API server knows its own schema, and `kubectl explain` reads it:

```bash
opsforge kubectl explain pod.spec
opsforge kubectl explain pod.spec.containers.ports
opsforge kubectl explain deployment.spec.strategy --recursive
```

Each field comes with its type and a description, straight from the version your cluster runs. It is faster than a
search engine, and never describes a different version.

> [!NOTE]
> `kubectl get pod hello -o yaml` shows a whole object, `status` included, plus fields the cluster filled in for
> you (defaults, `uid`, `creationTimestamp`). The manifest you write is much shorter: only what you want.
