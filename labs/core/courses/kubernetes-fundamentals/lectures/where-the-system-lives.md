---
title: Where the system lives
minutes: 6
resources:
  - { title: "K3s docs: Packaged components", url: "https://docs.k3s.io/installation/packaged-components" }
  - { title: "Kubernetes docs: Initial namespaces", url: "https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/#initial-namespaces" }
---
Kubernetes runs part of itself as ordinary pods. They live in `kube-system`:

```bash
opsforge kubectl get pods -n kube-system -o wide
```

| Pod | What it does |
|---|---|
| `coredns-...` | the cluster's DNS: every `web.shop.svc.cluster.local` answer (one pod, wherever the scheduler put it) |
| `traefik-...` | the ingress controller, one per node (a DaemonSet), on ports 80 and 443 of each node |
| `local-path-provisioner-...` | makes volumes for PersistentVolumeClaims from a folder on a node |
| `kube-state-metrics-...` | turns objects into metrics for the lab's monitoring (added by OpsForge, not K3s) |
| `helm-install-...` | finished Jobs (`Completed`) that installed Traefik and its CRDs |

What you will not find: the API server, the scheduler and the controller manager. In K3s they run inside the
`k3s` process on the server node, not as pods (kubeadm clusters run them as static pods in `kube-system`). The
kubelet is never a pod: it is the agent that runs pods.

## K3s's add-ons

K3s ships CoreDNS, Traefik, the local-path provisioner, metrics-server and a simple load balancer, as
**HelmChart** objects and manifests it applies at start. This lab turns two off: the load balancer (each site's
gateway plays that part) and metrics-server, so `kubectl top` answers `Metrics API not available`.

```bash
opsforge kubectl get helmcharts -n kube-system
```

## The other namespaces

- `kube-public`: meant for what anyone may read; here it holds only `kube-root-ca.crt`, which every namespace gets.
- `kube-node-lease`: one Lease per node, renewed every few seconds: the node heartbeats of section 7.
- `default`: where things go when you name no namespace.

> [!NOTE]
> Read `kube-system` as much as you like; do not change it. Deleting the CoreDNS pod is recovered by its
> Deployment, but editing its ConfigMap or Traefik's chart changes the cluster for every namespace at once.
