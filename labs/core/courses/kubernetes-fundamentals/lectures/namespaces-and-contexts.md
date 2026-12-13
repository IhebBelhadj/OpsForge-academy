---
title: Namespaces and contexts
minutes: 7
resources:
  - { title: "Kubernetes docs: Namespaces", url: "https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/" }
  - { title: "Kubernetes docs: Configure access to multiple clusters", url: "https://kubernetes.io/docs/tasks/access-application-cluster/configure-access-multiple-clusters/" }
---
A **namespace** is a folder for names. Two Deployments called `web` can live side by side in `shop` and in
`billing`; inside one namespace a name is unique per kind. Namespaces also carry what is shared by a team or an
app: access rules (RBAC), quotas, default limits.

```bash
opsforge kubectl get namespaces
```

This cluster has the four every cluster starts with, `default`, `kube-system`, `kube-public` and `kube-node-lease`,
plus the lab's own: `demo`, `webapp` and `flux-system`. Each lab you start gets one more, named `sb-` and an id:
yours while the lab runs, deleted when it ends.

## Namespaced or not

Most kinds live in a namespace: Pods, Deployments, Services, ConfigMaps. Some describe the whole cluster and live
in none: Nodes, Namespaces themselves, StorageClasses, PersistentVolumes.

```bash
opsforge kubectl api-resources --namespaced=true     # 77 kinds here
opsforge kubectl api-resources --namespaced=false    # 40 kinds
```

## Choosing the namespace

Every namespaced command works in one namespace:

| You type | It reads |
|---|---|
| `kubectl get pods` | the default namespace |
| `kubectl get pods -n kube-system` | `kube-system` |
| `kubectl get pods -A` | every namespace (a NAMESPACE column is added) |

A manifest may name its namespace in `metadata.namespace`; without one, it goes where `-n` (or the default) says.
That is why the manifests in this course have none: the same file works in any namespace.

## Contexts

kubectl reads its **kubeconfig** (`~/.kube/config` by default). A **context** in it names a cluster, a user and a
default namespace. On your own machine you switch with:

```bash
kubectl config get-contexts
kubectl config use-context staging
kubectl config set-context --current --namespace=shop   # change the default namespace
```

> [!NOTE]
> In this lab's terminal, `opsforge kubectl` passes `--namespace` with your lab's namespace on every call, and the
> flag beats the context. So the default is already yours; `-n` and `-A` still choose another. Do not change the
> lab's context: it is shared by the whole lab.
