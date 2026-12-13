---
title: Service discovery with DNS
minutes: 7
resources:
  - { title: "Kubernetes docs: DNS for Services and Pods", url: "https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/" }
---
Clients do not look up Service IPs. They use names, and the cluster's DNS server, **CoreDNS**, answers.

Every Service gets a name:

```
<service>.<namespace>.svc.cluster.local
```

so the Service `web` in the namespace `shop` is `web.shop.svc.cluster.local`, and its answer is the Service's
ClusterIP. The name exists as soon as the Service does, whether or not any pod is behind it.

## Short names

You rarely type the whole name. Every pod's `/etc/resolv.conf` points at CoreDNS (10.43.0.10 here) and lists
**search domains**, tried in order for a short name:

```
search shop.svc.cluster.local svc.cluster.local cluster.local b.lab a.lab c.lab
nameserver 10.43.0.10
options ndots:5
```

The last three come from the node's own resolver settings (here the lab's site domains).

So, from a pod in `shop`:

| You ask for | It resolves |
|---|---|
| `web` | `web.shop.svc.cluster.local`: the Service in your own namespace |
| `web.other` | `web.other.svc.cluster.local`: the Service `web` in the namespace `other` |
| `web.other.svc.cluster.local` | itself |

Use the short name for a Service in the same namespace, and `<service>.<namespace>` for any other. Your manifests
then work unchanged in every namespace you deploy them to.

## Trying it

A throwaway pod is the quickest DNS client:

```bash
opsforge kubectl run client --rm -it --image=busybox:1.37.0 --restart=Never -- sh
/ # nslookup web
/ # wget -qO- http://web
```

`--rm -it` attaches your terminal and deletes the pod when you leave the shell.

> [!NOTE]
> CoreDNS caches answers, misses included, for 30 seconds here. A name looked up just before its Service was
> created can keep failing for up to that long.
