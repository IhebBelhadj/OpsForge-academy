---
title: Imperative and declarative
minutes: 7
resources:
  - { title: "Kubernetes docs: Object management", url: "https://kubernetes.io/docs/concepts/overview/working-with-objects/object-management/" }
  - { title: "Kubernetes docs: Declarative management with kubectl apply", url: "https://kubernetes.io/docs/tasks/manage-kubernetes-objects/declarative-config/" }
---
There are two ways to make objects with kubectl.

**Imperative**: you give a command, and kubectl builds the object for you.

```bash
opsforge kubectl run hello --image=traefik/whoami:v1.11.0
opsforge kubectl create deployment web --image=traefik/whoami:v1.11.0 --replicas=3
opsforge kubectl scale deployment web --replicas=5
```

Quick, good for trying things out, and good for one-off work. But afterwards nothing records what you did, or why,
or what the object should look like. The next person (or you next month) has to read the cluster to find out.

**Declarative**: you write the object in a file, a **manifest**, and ask the cluster to make it so.

```bash
opsforge kubectl apply -f hello.yaml
```

`apply` creates the object if it is missing and updates it if it exists, changing only what your file changed. Run
it twice and nothing happens the second time. You edit the file, apply again, and the cluster follows.

## Why manifests win

Manifests are text, so they go in **git**: every change is reviewed, has an author and a reason, and can be undone
by reverting a commit. The same files build a second cluster identical to the first. And they say what you *want*,
which is what Kubernetes works from anyway.

A good habit: try a command imperatively, then let kubectl write the manifest for you, and keep the file.

```bash
opsforge kubectl run hello --image=traefik/whoami:v1.11.0 --dry-run=client -o yaml > hello.yaml
```

`--dry-run=client` builds the object without sending it; `-o yaml` prints it. Trim what you do not need, add your
labels, and `apply` it.

> [!NOTE]
> `kubectl delete -f hello.yaml` deletes what a file describes, and `kubectl diff -f hello.yaml` shows what `apply`
> would change before you run it.
