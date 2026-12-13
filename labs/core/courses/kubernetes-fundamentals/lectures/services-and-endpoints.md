---
title: Services and their endpoints
minutes: 9
resources:
  - { title: "Kubernetes docs: Service", url: "https://kubernetes.io/docs/concepts/services-networking/service/" }
  - { title: "Kubernetes docs: EndpointSlices", url: "https://kubernetes.io/docs/concepts/services-networking/endpoint-slices/" }
---
Pods come and go, and each new one has a new IP address. Clients need one address that stays. A **Service** is
that address: a name and a virtual IP in front of a set of pods, chosen by a **selector**.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  selector:
    app: web            # every ready pod with this label, in this namespace
  ports:
    - port: 80          # the port clients call on the Service
      targetPort: http  # the pod's port: a number, or a container port's name
```

The default type, **ClusterIP**, gives the Service an address from the cluster's service range (10.43.x.x here),
reachable from every pod in the cluster and from no one outside it.

## Endpoints

A controller watches the Service's selector and keeps a list of the matching pods' addresses in
**EndpointSlices**. Every matching pod is listed with a `ready` condition, and traffic goes only to the ready ones:
a pod that is starting, or failing its readiness probe, stays in the list (`ready: false`) but gets no traffic.

```bash
opsforge kubectl get service web
opsforge kubectl get endpointslices -l kubernetes.io/service-name=web
```

An empty list (`<unset>`) is the most common Service bug: the selector does not match the pods' labels (a typo, a
label that changed). The Service exists and has its IP, but nothing answers behind it. Pods that match but are
not ready are listed, so check their `ready` condition too:

```bash
opsforge kubectl get endpointslices -l kubernetes.io/service-name=web \
  -o jsonpath='{range .items[*].endpoints[*]}{.addresses[0]} {.conditions.ready}{"\n"}{end}'
```

## How traffic gets there

Nothing listens on a Service's IP. **kube-proxy**, on every node, watches Services and EndpointSlices and programs
the node's packet filter (iptables or nftables): a packet to `10.43.x.x:80` is rewritten to the address of one of
the ready pods, picked at random, on whatever node it runs. Each new connection may go to a different pod; that is
the load balancing.

> [!NOTE]
> Name your container ports (`name: http`) and target them by name. The Service then keeps working when a new
> version of the app listens on another port number: only the pod template changes.
