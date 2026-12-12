---
title: Output formats
minutes: 7
resources:
  - { title: "kubectl reference: Output formats", url: "https://kubernetes.io/docs/reference/kubectl/#output-options" }
  - { title: "kubectl reference: JSONPath support", url: "https://kubernetes.io/docs/reference/kubectl/jsonpath/" }
---
`kubectl get` prints a short table. The `-o` flag chooses what else it prints.

| Flag | Prints |
|---|---|
| (none) | the default columns |
| `-o wide` | more columns: a pod's IP and node, a node's addresses and versions |
| `-o yaml`, `-o json` | the whole object, `status` included |
| `-o name` | just `kind/name`, one per line: handy in scripts |
| `-o jsonpath='{...}'` | chosen fields |
| `-o custom-columns=...` | a table with the columns you choose |

## Labels in the table

```bash
opsforge kubectl get pods --show-labels
opsforge kubectl get pods -L app,tier
```

`--show-labels` adds every label; `-L` adds one column per label you name.

## JSONPath

`-o jsonpath` walks the object as JSON. `{.status.phase}` is one field; `{.items[*].metadata.name}` is a field of
every object in a list; `{range}` loops, so each one gets its own line:

```bash
opsforge kubectl get pod hello -o jsonpath='{.status.podIP}'
opsforge kubectl get pods -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.spec.nodeName}{"\n"}{end}'
```

It is how scripts and checks read the cluster: this course's labs check your work exactly this way.

## Custom columns

When you want a table of your own:

```bash
opsforge kubectl get pods -o custom-columns=NAME:.metadata.name,NODE:.spec.nodeName,IMAGE:.spec.containers[0].image
```

Each column is `HEADER:path`, with the same paths as JSONPath, minus the braces.

> [!NOTE]
> Not sure of a path? Print the object with `-o yaml` and follow the indentation down to the field.
