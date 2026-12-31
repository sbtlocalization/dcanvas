---
epic:
parent:
status: Done
priority: 2
blocked by:
kind: Task
mode: HITL
tier: high
---

# Sub-tasks

<!-- live the following block unchanged -->
```base
summaries: {}
filters:
  and:
    - parent == [this.file]
formulas:
  is_blocked: |-
    note["blocked by"].reduce(
      value.asFile().properties.status != 'Done' || acc,
      false
    )
  progress_icon: |-
    if(status == "Done",
      icon('square-check-big'),
      if(formula.is_blocked,
        icon('construction'), 
        icon('square')
      )
    )
  progress_sort: |-
    if(status == "Done", 
      20, 
      if(formula.is_blocked, 
        10, 
        if(status == 'In progress', 
          5, 
          0)))
  progress_string: |-
    if(status == "Done", 
      "Done", 
      if(formula.is_blocked, 
        "On hold",
        "Ready"))
  priority: if(priority, icon('tally-' + priority), null)
properties:
  note.status:
    displayName: status
  file.name:
    displayName: task
  formula.progress_icon:
    displayName: " "
  formula.progress_string:
    displayName: Tasks that are
views:
  - type: table
    name: Таблиця
    groupBy:
      property: formula.progress_string
      direction: DESC
    order:
      - formula.progress_icon
      - file.name
      - formula.priority
      - status
      - blocked by
      - epic
    sort:
      - property: formula.progress_sort
        direction: ASC
      - property: priority
        direction: DESC
      - property: file.basename
        direction: ASC
    summaries: {}
    columnSize:
      formula.progress_icon: -56
      note.status: 125
      note.blocked by: 332

```
<!-- end unchanged block -->

# What to build

The baseline is `autog` 0.13.0, which both Go modules already require. Its set of public options is the same as in 0.12.0, but the handling of parallel edges, Brandes-Köpf positioning and two edge routers changed, so node positions may differ from what `v1.1.2` produces.

Redesign the public API of the reference layout package so that the maintainer can choose the shape of the graph the engine sees, tune the engine, and compare the results by eye. The maintainer is the only consumer of the library, so backward compatibility is **not** a constraint: the loop-strategy type, its values and its option are removed, not deprecated. The default layout changes on purpose. The API stays engine-neutral as required by [[ADR-0011 - An in-repo reference CLI is a round-tripping consumer and the layout engine stays swappable|ADR-0011]]: the package's own types, no engine types. The format and the schema do not change; this is a library-only change under [[ADR-0016 - The module version follows the format version and library-only changes go into the patch|ADR-0016]], released by [[0029 - Release v1.1.3]].

## Graph shape

A `Shape`, selected with `WithShape`, says which edges the engine sees.

| Value | Cycles | Convergences |
|---|---|---|
| `ShapeFull` | kept | all incoming edges kept |
| `ShapeDAG` | removed | all incoming edges kept |
| `ShapeDeepestTree` (default) | removed | one incoming edge kept: the one from the deepest source |
| `ShapeFirstTree` | removed | one incoming edge kept: the first in document order |

- "Removed" means removed from the layout graph only. Every edge stays in the canvas with its `d-kind` unchanged.
- `ShapeFull` gives the engine every edge, marked loops included, and lets the engine break the cycles itself.
- The other three shapes remove cycles the same way: first every edge with `d-kind: "loop"` is dropped, then the library finds the remaining back-edges with its own depth-first traversal and drops those too. This is needed because `d-kind` is optional, so a valid dialogue may contain unmarked cycles.
- The traversal is deterministic. It starts at the start of the dialogue (the node with no incoming edge once marked loops are dropped) and follows outgoing edges in document edge order. **Accepted assumption: every dialogue has exactly one start.** No special layout handling for several starts is wanted. If no node qualifies, because unmarked cycles lead back to the start, begin at the first node in document order. The traversal must still cover every node and terminate when the assumption does not hold.
- Depth is the length of the **longest** path from the start over the edges that remain after cycle removal. It is computed once, before any convergence edge is dropped.
- A convergence node is a node with more than one incoming edge after cycle removal. In the tree shapes it keeps exactly one, with **no exceptions**; parallel edges between the same two nodes count as separate incoming edges. `ShapeDeepestTree` breaks a depth tie by document edge order. A removed back-edge is never the edge kept.
- Unchanged behaviour: an empty set of layout edges is a successful no-op, nodes referenced by no layout edge stay where they are, and an engine failure is returned as an error.

## Engine controls

| Option | Values (the first is the default) |
|---|---|
| `WithLayering` | `LayeringNetworkSimplex`, `LayeringLongestPath` |
| `WithOrdering` | `OrderingWeightedMedian`, `OrderingNone` |
| `WithAlignment` (the engine calls it positioning) | `AlignSinkColoring`, `AlignCenter` (engine: vertical align), `AlignRight` (engine: pack right), `AlignNetworkSimplex`, `AlignBrandesKoepf` (balanced), `AlignBrandesKoepfBottomRight`, `AlignBrandesKoepfBottomLeft`, `AlignBrandesKoepfTopRight`, `AlignBrandesKoepfTopLeft` |
| `WithCycleBreaking` | `CycleBreakingDFS`, `CycleBreakingGreedy` |
| `WithLayerSpacing` | number, default 200 |
| `WithNodeSpacing` | number, default 60 |
| `WithLongEdgeSpacing` (engine: virtual node fixed size) | number, default 0 |
| `WithThoroughness` (network simplex thoroughness) | number, default 28 |

- The four named Brandes-Köpf variants are the engine's forced layout indices 0, 1, 2 and 3 in the order listed (verified in 0.13.0).
- Cycle breaking matters only under `ShapeFull`; the other shapes hand the engine an acyclic graph.
- Node sizes keep coming from each node's `Width` and `Height`, which covers the engine's node-size options.
- Engine limitations worth a doc comment: the engine documents its Brandes-Köpf alignment as not aware of node sizes, its network-simplex alignment is slow above a few dozen nodes, and 0.13.0 caps the long-edge spacing at the tallest node height.

**Deliberately not exposed**, to be recorded with the reasons in the new ADR:

- Edge routing: it only computes edge points and never moves a node (verified in 0.13.0), and a canvas stores only node positions.
- Virtual-node output and the monitor: they do not affect positions; not wanted **for now**.
- The no-op positioning: it yields no coordinates.
- The non-deterministic greedy cycle breaker: a comparison has to be repeatable.

## CLI

`dcanvas layout` replaces `--loop` with `--shape full|dag|deepest-tree|first-tree`, defaulting to `deepest-tree`. No other layout control gets a flag. An unknown value is an error and nothing is written.

## Documentation

A new ADR supersedes [[ADR-0009 - Layout may read x-kind and the loop strategy is configurable|ADR-0009]], following the repository's ADR rules. It carries forward what still holds (layout belongs to the library, is optional, reads `d-kind` and sizes each node from its own dimensions) and records the shapes, the new default, the single-start assumption and the exclusions above. Its file name must contain no apostrophe or any other character that the Go module zip rejects: v1.1.0 was unusable for that reason. `CONTEXT.md` says that loop edges are excluded by default and points at the old ADR; bring it up to date. The specification and the schema are not touched.

## Out of scope

A comparison command or recipe, CLI flags for the engine controls, showing routed edges, and the release itself.

## Human check

Before the task is closed, the maintainer looks at the new default layout of one of their own real dialogues and accepts it. Hence `HITL`.

The maintainer accepted the default layout of the Kaidan dialogue and the documented limitation that `ShapeFull` can yield different positions across runs for reciprocal edges; see [[ADR-0019 - Choose layout graph shapes and engine controls|ADR-0019]].

# Acceptance criteria

- [x] `Layout` with no options behaves as `ShapeDeepestTree` with the default value of every control in the table.
- [x] A test with branches of unequal depth shows that `ShapeDeepestTree` keeps the incoming edge from the deeper branch, and a tie keeps the first edge in document order.
- [x] A test shows that `ShapeFirstTree` keeps the first incoming edge in document order even when another source is deeper.
- [x] Tests show that an unmarked cycle is removed under `ShapeDAG` and both tree shapes, including a canvas where an unmarked back-edge leads to the start, and that the back-edge is never the edge kept.
- [x] Tests show that `ShapeFull` keeps every edge and that `ShapeDAG` keeps every incoming edge of a convergence node.
- [x] A test shows that after layout under any shape the canvas has the same edges with the same `d-kind` values as before; only node positions change.
- [x] Every option and value in the table can be selected, and each runs without error on a canvas that has both a cycle and a convergence.
- [x] The default layout produces no overlapping nodes.
- [x] The loop-strategy type, values and option are gone, and no engine type appears in an exported signature.
- [x] `dcanvas layout --shape` accepts the four values, `--loop` is gone, and the CLI tests and golden output are updated.
- [x] A new ADR supersedes [[ADR-0009 - Layout may read x-kind and the loop strategy is configurable|ADR-0009]], the old decision is marked superseded, and `CONTEXT.md` matches the new behaviour.
- [x] `just ci` passes.
- [x] The maintainer has looked at the default layout of a real dialogue and accepted it.
