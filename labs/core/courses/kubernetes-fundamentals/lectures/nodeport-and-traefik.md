---
title: NodePort, LoadBalancer and Traefik
minutes: 7
resources:
  - { title: "Kubernetes docs: Service types", url: "https://kubernetes.io/docs/concepts/services-networking/service/#publishing-services-service-types" }
  - { title: "K3s docs: Networking services", url: "https://docs.k3s.io/networking/networking-services" }
---
A ClusterIP Service is reachable only inside the cluster. Three ways get traffic in from outside.

## NodePort

`type: NodePort` keeps the ClusterIP and also opens one port, from 30000 to 32767, on **every node**. Traffic to
any node's address on that port reaches the Service's pods, wherever they run.

```bash
opsforge kubectl -n kube-system get service kube-state-metrics
```

```
NAME                 TYPE       CLUSTER-IP      EXTERNAL-IP   PORT(S)          AGE
kube-state-metrics   NodePort   10.43.176.122   <none>        8080:30808/TCP   50d
```

`8080:30808` reads: the Service's port 8080, opened on every node as 30808. NodePorts are simple, but the port
numbers are odd, every node opens them, and clients must know a node's address.

## LoadBalancer

`type: LoadBalancer` asks the cloud for a load balancer with a public address, in front of the NodePorts. In a cloud
provider's cluster, a controller makes one and writes its address into `EXTERNAL-IP`. This lab has no cloud, and
K3s's own small load balancer (servicelb) is turned off, so a LoadBalancer Service waits forever:

```bash
opsforge kubectl -n kube-system get service traefik
```

```
NAME      TYPE           CLUSTER-IP     EXTERNAL-IP   PORT(S)                      AGE
traefik   LoadBalancer   10.43.187.48   <pending>     80:31235/TCP,443:32420/TCP   50d
```

## What the lab does instead: Traefik

**Traefik** is an HTTP proxy that runs in the cluster as a DaemonSet, one pod per node, each listening on its
node's ports 80 and 443 (`hostPort`). Each site's gateway forwards its public address to its node, so an HTTP
request entering site b is received by the Traefik pod on b's node, which picks the destination Service from the
request's host name and path, and sends it on to that Service's pods.

That is **Ingress**: one entry point for HTTP, routing by name and path, in front of many ClusterIP Services.
Course 3 covers it: Ingress objects, the Gateway API, and keeping traffic in the region it entered.
