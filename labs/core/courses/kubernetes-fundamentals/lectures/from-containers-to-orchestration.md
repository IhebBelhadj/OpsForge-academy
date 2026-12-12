---
title: From containers to orchestration
minutes: 6
resources:
  - { title: "Kubernetes docs: Overview", url: "https://kubernetes.io/docs/concepts/overview/" }
  - { title: "Kubernetes docs: Containers", url: "https://kubernetes.io/docs/concepts/containers/" }
---
A **container** is a process with walls around it. The kernel gives it its own view of the filesystem, the network
and the process list (namespaces), and caps what it may use (cgroups). An **image** is the filesystem it starts
from, built once and run anywhere. A **container runtime** (containerd, Docker) pulls images and starts, stops and
deletes containers on the machine it runs on.

That is all a runtime does, and it is a lot less than running an application. It leaves you to answer:

- **Where?** Which machine has room for this container right now?
- **What if it dies?** A crashed process, or a whole machine gone: who starts it again, and where?
- **How many?** Three copies behind one address, and more at peak.
- **How do they find each other?** Containers on different machines need addresses that survive restarts.
- **How do I change it?** A new version, rolled out without dropping requests, and rolled back when it is wrong.

On one machine you can answer these by hand. On ten, spread over regions, you need a program that answers them all
the time. That program is an **orchestrator**, and Kubernetes is the one most of the industry settled on.

## What Kubernetes adds

You describe what you want in **objects**: "three copies of this image, reachable as `web`". Kubernetes stores them,
picks machines, starts the containers through each machine's runtime, watches them, and puts things right when
reality drifts: a replacement for a crashed container, new copies elsewhere when a machine disappears. You stop
operating containers and start declaring them.

> [!NOTE]
> Kubernetes does not replace the runtime: every node still runs containerd. It drives it, from one API for the
> whole cluster.

## This course's cluster

Your lab is three sites, **a**, **b** and **c**, each standing in for a cloud region, joined by a simulated
internet with real delay. One Kubernetes cluster spans all three. That is how clusters run in a cloud: spread over
failure domains, so that losing one does not lose the application. The next lecture names its parts.
