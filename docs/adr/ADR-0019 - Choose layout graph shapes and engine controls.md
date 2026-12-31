---
adr-status: Accepted
supersedes: "[[ADR-0009 - Layout may read x-kind and the loop strategy is configurable|ADR-0009]]"
superseded-by:
---

# Choose layout graph shapes and engine controls

Dropping marked loops alone does not make a dialogue a tree: valid canvases can contain unmarked cycles, and branches can converge. The maintainer needs to compare what the same dialogue looks like with different subsets of edges and different layered-layout settings, without changing its content.

## Decision

Layout remains an optional operation owned by the reference library. It still reads `d-kind` and takes each node's size from its own width and height. It writes only node positions: edges, including any loop markings, stay in the canvas. The API uses the library's own types, keeping the engine swappable as decided in [[ADR-0011 - An in-repo reference CLI is a round-tripping consumer and the layout engine stays swappable|ADR-0011]]. The format and schema do not change.

Replace the old loop strategies with four layout graph shapes:

| Shape | Edges used to compute positions |
|---|---|
| Full | Every edge, marked loops included; the engine breaks cycles. |
| DAG | Drop marked loops and remaining back-edges; keep all incoming edges at convergences. |
| Deepest tree (default) | Start with the DAG and keep only the incoming edge from the deepest source at each convergence. |
| First tree | Start with the DAG and keep only the first incoming edge at each convergence in document order. |

A dialogue is assumed to have exactly one start: the node with no incoming edge after marked loops are dropped. Depth-first traversal begins there, follows outgoing edges in document order, and drops edges back to active ancestors. If no start qualifies, traversal begins at the first node in document order. If traversal does not reach every node, it continues in document node order until all nodes are visited; there is no special layout for multiple starts.

Depth is the longest path from the start in the acyclic graph, calculated before removing any convergence edges. Ties go to the first edge in document order, including ties between sources unreachable from the start. Parallel edges count separately: both tree shapes keep exactly one incoming edge at every convergence. The deepest tree is the default so a shared continuation follows the branch that reaches it deepest, rather than whichever branch happens to be listed first.

The library exposes layering, ordering, alignment, cycle breaking (for Full), layer spacing, node spacing, long-edge spacing and network-simplex thoroughness. The CLI exposes only the shape, via `dcanvas layout --shape`. Without layout edges, layout succeeds without moving anything. Nodes not referenced by any layout edge keep their positions, and engine failures remain errors.

## Deliberate exclusions

- **Edge routing:** in `autog` 0.13.0 it computes edge points without moving any nodes, and the canvas stores only node positions.
- **Virtual-node output and the monitor:** neither affects node positions; neither is needed for now.
- **No-op positioning:** it provides no computed coordinates.
- **Randomized greedy cycle breaking:** the engine's optional randomized tie selection is not exposed because visual comparisons should be repeatable. This does not guarantee repeatable coordinates for Full: `autog` 0.13.0's shared cycle prepass reverses reciprocal edges in map iteration order, which can vary positions even with randomized tie selection disabled. Full still passes every canvas edge in its original direction; the acyclic shapes avoid this reciprocal-edge limitation.
