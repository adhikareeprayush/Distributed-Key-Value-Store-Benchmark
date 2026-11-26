# Causal Delivery Buffer Specification

## Overview

The causal delivery buffer ensures that `ReplicateRequest` messages are applied only when all their causal dependencies are satisfied. Messages that cannot yet be applied are temporarily stored in a hold buffer and retried when the system state changes.

This guarantees **causal consistency** in distributed replication: no operation is applied before the operations it depends on.

---

## Core Concept

Each incoming `ReplicateRequest` is processed in one of two ways:

1. **Immediately applied** if all dependencies are satisfied
2. **Buffered (held)** if at least one dependency is not yet satisfied

---

## Data Model

### ReplicateRequest

Each request contains:

```text id="req1"
ReplicateRequest {
    key: string
    value: any
    deps: []Dependency
}
```

### Dependency

A dependency is defined as:

```text id="req2"
Dependency {
    key: string
    min_ts: int64
}
```

---

## Store Interface

The system interacts with a key-value store that tracks versioned values:

```text id="req3"
store.Get(key) -> {
    value: any
    Timestamp: int64
}
```

The timestamp represents the latest applied version of the key.

---

## Dependency Rule

A dependency is considered **satisfied** when:

```text id="rule1"
store.Get(key).Timestamp >= min_ts
```

This means the store has already applied an update to `key` that is at least as recent as required by `min_ts`.

---

## Processing Logic

### On Receive (ReplicateRequest)

When a `ReplicateRequest` arrives:

#### Step 1: Check dependencies

For each dependency in `req.deps`, verify whether:

```text id="check1"
store.Get(dep.key).Timestamp >= dep.min_ts
```

---

#### Step 2: Decide execution path

### Case A: All dependencies satisfied

If every dependency is satisfied:

* Apply the request immediately
* Update the store
* Trigger `Apply()`

---

### Case B: Some dependencies missing

If at least one dependency is not satisfied:

* Place the request into the **hold buffer**
* Do not apply yet

---

## Hold Buffer

The buffer stores pending requests:

```text id="buf1"
heldQueue: Queue<ReplicateRequest>
```

Requests remain in the buffer until they become executable.

---

## Apply() Procedure

The `Apply()` function is responsible for re-evaluating buffered requests.

### Trigger

`Apply()` is invoked after:

* a successful application of a request
* or any store update that may unblock dependencies

---

### Algorithm

On every `Apply()`:

#### Step 1: Scan buffer

Iterate over all requests in `heldQueue`.

---

#### Step 2: Re-check dependencies

For each request:

* Re-evaluate all dependencies using current store state

---

#### Step 3: Identify executable requests

If all dependencies are now satisfied:

* Remove request from buffer
* Apply it to the store

---

#### Step 4: Repeat

Because applying one request may unblock others, the buffer MUST be re-scanned until no further progress can be made.

---

## Correctness Properties

### Causal Safety

A request is only applied if:

```text id="prop1"
∀ dep ∈ deps:
store.Get(dep.key).Timestamp >= dep.min_ts
```

This guarantees no operation is applied before its causal prerequisites.

---

### Eventual Progress

If dependencies eventually become satisfied, buffered requests will eventually be applied.

---

### Determinism

Given the same set of incoming requests and store state transitions, the final applied state is deterministic.

---

## Complexity Considerations

Let:

* `n` = number of buffered requests
* `d` = average dependencies per request

Each `Apply()` may cost:

```text id="complex1"
O(n * d)
```

Optimizations (optional):

* index buffer by dependency keys
* track dependency counters per request
* maintain reverse dependency graph

---

## Edge Cases

### 1. Circular Dependencies

If two requests depend on each other, neither will ever become applicable.

Mitigation strategies:

* timeout eviction
* cycle detection (optional enhancement)

---

### 2. Missing Keys

If `store.Get(key)` returns null or uninitialized:

Treat timestamp as:

```text id="edge1"
Timestamp = 0
```

---

### 3. Repeated Re-checks

Requests may move between:

* buffer → applied
* buffer → buffer (still blocked)

This is expected behavior.

---

## Summary

The causal buffer ensures:

* No request is applied before its dependencies
* Out-of-order delivery is safely handled
* System converges to a causally consistent state

It acts as a **reordering layer on top of replication**, guaranteeing correctness even under network delays and reordering.
