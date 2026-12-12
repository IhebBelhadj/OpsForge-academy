---
title: Multi-container pods
minutes: 8
resources:
  - { title: "Kubernetes docs: Init containers", url: "https://kubernetes.io/docs/concepts/workloads/pods/init-containers/" }
  - { title: "Kubernetes docs: Sidecar containers", url: "https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/" }
---
Most pods have one container. Two patterns put more in one pod.

## Sidecars

A **sidecar** helps the main container and lives as long as it does: it ships the app's log files, refreshes a
certificate, or proxies its traffic. Because they share the pod's volumes and network, the sidecar can read files
the app writes and reach it on `localhost`, without the app knowing it is there.

```yaml
spec:
  volumes:
    - name: logs
      emptyDir: {}            # an empty folder that lives as long as the pod
  containers:
    - name: app
      image: busybox:1.37.0
      command: ["sh", "-c", "while true; do date >> /var/log/app/app.log; sleep 1; done"]
      volumeMounts: [{ name: logs, mountPath: /var/log/app }]
    - name: sidecar
      image: busybox:1.37.0
      command: ["sh", "-c", "tail -F /var/log/app/app.log"]
      volumeMounts: [{ name: logs, mountPath: /var/log/app }]
```

`kubectl logs <pod> -c sidecar` shows the sidecar's output: here, the app's file. In a pod with several
containers, `-c` names the one you want.

## Init containers

An **init container** runs *before* the others, to completion: it waits for a database, prepares a folder, fetches
a configuration. Init containers run one at a time, in order; each must exit with 0 before the next starts, and the
app's containers start only after all of them. If one fails, the kubelet restarts it (with the pod's restart
policy) and the app waits.

```yaml
spec:
  initContainers:
    - name: wait-for-db
      image: busybox:1.37.0
      command: ["sh", "-c", "until nslookup db; do sleep 2; done"]
```

While it waits, `kubectl get pods` shows `Init:0/1`: none of the one init containers has finished.

> [!NOTE]
> Since Kubernetes 1.29, an init container with `restartPolicy: Always` is a **native sidecar**: it starts before
> the app, keeps running beside it, and stops after it. Use it for sidecars that must be up before the app.
