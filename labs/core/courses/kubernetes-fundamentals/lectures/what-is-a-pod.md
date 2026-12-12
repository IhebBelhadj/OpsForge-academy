---
title: What a pod is
minutes: 7
resources:
  - { title: "Kubernetes docs: Pods", url: "https://kubernetes.io/docs/concepts/workloads/pods/" }
---
Kubernetes never runs a container on its own. The smallest thing it schedules is a **pod**: one or more containers
that always run together, on the same node, and share two things.

- **One network.** Every container in a pod has the same IP address and the same ports. They reach each other on
  `localhost`, and two of them cannot both listen on port 80.
- **Volumes.** A volume declared in the pod can be mounted by any of its containers, so they can share files.

Everything else is separate: each container has its own image, its own filesystem, its own process and its own
resource limits.

## One process per container

Put one process in each container: a web server, not a web server plus a cron daemon plus a log shipper. Then
the kubelet knows exactly what "the container exited" means, logs come from one source, and each piece can be
restarted, limited and upgraded alone. When two processes must live together (they share files, or one only
serves the other), make them two containers in one pod. The third lecture of this section shows how.

## Pods are disposable

A pod is never repaired or moved. When its node dies, the pod dies with it; when you change its image, it is
replaced, not edited. A new pod has a new name and a new IP address. This is why you almost never create pods by
hand: a **controller** (a Deployment, next section) creates them and creates new ones when they go, and a
**Service** (section 5) gives them one stable address.

```bash
opsforge kubectl get pods -o wide
```

`READY 1/1` counts the pod's containers that are ready; `IP` is the pod's own address on the cluster network
(10.42.x.x here, a different range on each node); `NODE` is where the scheduler put it.

> [!NOTE]
> A few pod fields can be changed in place, the image among them, but most cannot. The usual way to change a pod
> is to replace it: change its controller's template, or delete it and apply the new manifest.
