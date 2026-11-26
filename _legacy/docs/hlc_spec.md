# Hybrid Logical Clock (HLC) Specification

## Overview

The Hybrid Logical Clock (HLC) provides causally ordered timestamps while remaining close to physical wall-clock time. It combines:

* A physical timestamp component (`l`) derived from the local wall clock.
* A logical counter component (`c`) used to distinguish events that occur at the same physical time.

An HLC timestamp is represented as:

```text
(l, c)
```

where:

| Field | Type  | Description                                   |
| ----- | ----- | --------------------------------------------- |
| l     | int64 | Physical time in nanoseconds since Unix epoch |
| c     | int32 | Logical counter                               |

The HLC guarantees:

1. Monotonic timestamps within a node.
2. Preservation of causal ordering across nodes.
3. Timestamps remain close to physical time.

---

## Terminology

### Local Clock

```text
wallNow() -> int64
```

Returns the current wall-clock time in nanoseconds.

### Timestamp

```text
Timestamp {
    l int64
    c int32
}
```

### Node State

Each node maintains exactly one HLC state:

```text
state = (l, c)
```

Initially:

```text
l = wallNow()
c = 0
```

---

## Invariants

The implementation MUST maintain the following invariants:

### Monotonicity

For any sequence of generated or received timestamps on a node:

```text
T1 <= T2 <= T3 <= ...
```

under HLC ordering.

### Counter Non-Negativity

```text
c >= 0
```

at all times.

### Physical Time Bound

```text
l >= previous_l
```

for every state transition.

The logical component is used only when physical time alone is insufficient to preserve ordering.

---

## Timestamp Ordering

Two timestamps are compared lexicographically.

Given:

```text
T1 = (l1, c1)
T2 = (l2, c2)
```

then:

```text
T1 < T2
```

iff:

```text
l1 < l2
```

or

```text
l1 == l2 && c1 < c2
```

Similarly:

```text
T1 == T2
```

iff:

```text
l1 == l2 && c1 == c2
```

and

```text
T1 > T2
```

iff:

```text
T2 < T1
```

---

## Local Event (Send)

### Purpose

Generate a timestamp for an outgoing message or local event.

### Inputs

None.

### Algorithm

Let:

```text
now = wallNow()
```

Compute:

```text
l' = max(l, now)
```

If:

```text
l' == l
```

then:

```text
c = c + 1
```

otherwise:

```text
c = 0
```

Update local state:

```text
l = l'
```

Return:

```text
(l, c)
```

### Pseudocode

```text
Send():
    now = wallNow()

    l' = max(l, now)

    if l' == l:
        c = c + 1
    else:
        c = 0

    l = l'

    return (l, c)
```

### Rationale

When physical time advances, the logical counter resets.

When physical time does not advance, the logical counter guarantees uniqueness and monotonicity.

---

## Receive Event

### Purpose

Merge a received timestamp into local state while preserving causality.

### Inputs

```text
msg_l int64
msg_c int32
```

### Algorithm

Let:

```text
now = wallNow()
```

Compute:

```text
l' = max(l, msg_l, now)
```

Three cases exist:

#### Case 1: Local Time Wins

If:

```text
l' == l
```

then:

```text
c = c + 1
```

#### Case 2: Remote Time Wins

Else if:

```text
l' == msg_l
```

then:

```text
c = msg_c + 1
```

#### Case 3: Wall Clock Wins

Else:

```text
c = 0
```

Update:

```text
l = l'
```

Return:

```text
(l, c)
```

### Pseudocode

```text
Receive(msg_l, msg_c):
    now = wallNow()

    l' = max(l, msg_l, now)

    if l' == l:
        c = c + 1
    else if l' == msg_l:
        c = msg_c + 1
    else:
        c = 0

    l = l'

    return (l, c)
```

### Rationale

The maximum physical component determines the merged physical time.

The logical counter identifies which source supplied that maximum value and ensures causal ordering is preserved.

---

## Serialization Format

### Binary Representation

Recommended binary encoding:

```text
+----------------+----------------+
| l (8 bytes)    | c (4 bytes)    |
+----------------+----------------+
```

Total:

```text
12 bytes
```

Encoding SHOULD use network byte order (big-endian).

### JSON Representation

```json
{
  "l": 1712345678901234567,
  "c": 3
}
```

---

## Error Handling

### Invalid Timestamp

A received timestamp is invalid if:

```text
msg_c < 0
```

Implementations SHOULD reject invalid timestamps.

### Counter Overflow

If `c` reaches the maximum representable value of `int32`:

```text
2147483647
```

the implementation SHOULD return an error rather than silently wrapping.

---

## Thread Safety

If the HLC is accessed concurrently, updates to `(l, c)` MUST be atomic.

Implementations MAY use:

* Mutexes
* Atomic compare-and-swap loops
* Other synchronization primitives

provided monotonicity is preserved.

---

## Examples

### Consecutive Local Events

Initial state:

```text
(1000, 0)
```

Send:

```text
wallNow() = 1000
```

Result:

```text
(1000, 1)
```

Send again:

```text
wallNow() = 1000
```

Result:

```text
(1000, 2)
```

### Receive Newer Timestamp

Local:

```text
(1000, 2)
```

Message:

```text
(1010, 4)
```

Wall clock:

```text
1005
```

Result:

```text
(1010, 5)
```

### Wall Clock Ahead

Local:

```text
(1000, 2)
```

Message:

```text
(1000, 1)
```

Wall clock:

```text
1020
```

Result:

```text
(1020, 0)
```
