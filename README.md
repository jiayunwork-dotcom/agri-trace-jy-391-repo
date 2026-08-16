# agri-trace

A dependency-free supply-chain traceability engine for agricultural products.
It builds a directed graph of batch → parent links and can trace any batch back
to its origin, while validating referential integrity (missing parents) and
acyclicity.

## Input format

One record per line, pipe-separated:

```
<batch_id>|<stage>|<parent_id>|<location>|<timestamp>
```

An empty `parent_id` marks a root (seed/origin) batch.

```
B3|PACKING|B2|plant-2|2024-03-01T10:00:00Z
B2|PROCESSING|B1|plant-1|2024-02-20T09:00:00Z
B1|HARVEST||farm-A|2024-02-10T08:00:00Z
```

## Usage

```bash
agri-trace -input example/chain.log -batch B3
```

Malformed records, unknown batches, or cycles surface as controlled errors —
never panics.
