// SPDX-FileCopyrightText: © 2026 SBT Localization https://sbt.localization.com.ua
// SPDX-FileContributor: Serhii Olendarenko <sergey.olendarenko@gmail.com>
//
// SPDX-License-Identifier: BlueOak-1.0.0

package layout

import (
	"reflect"
	"testing"

	"github.com/nulab/autog"
	"github.com/nulab/autog/graph"
	"github.com/sbtlocalization/dcanvas"
)

// sized returns a node with an id and a bounding box; X/Y default to 0 so a
// post-layout move is observable.
func sized(id string, w, h int) *dcanvas.Node {
	return &dcanvas.Node{ID: id, Width: w, Height: h}
}

func edge(from, to string) *dcanvas.Edge {
	return &dcanvas.Edge{FromNode: from, ToNode: to}
}

func TestLayout_ConnectedGraphPositionsAndNoOverlap(t *testing.T) {
	c := &dcanvas.Canvas{
		Nodes: []*dcanvas.Node{
			sized("a", 400, 300),
			sized("b", 200, 150),
			sized("c", 400, 300),
			sized("d", 100, 100),
		},
		Edges: []*dcanvas.Edge{
			edge("a", "b"),
			edge("a", "c"),
			edge("b", "d"),
			edge("c", "d"),
		},
	}

	if err := Layout(c); err != nil {
		t.Fatalf("Layout on a connected graph should succeed, got: %v", err)
	}

	// At least one node must move off the default (0,0).
	moved := false
	for _, n := range c.Nodes {
		if n.X != 0 || n.Y != 0 {
			moved = true
			break
		}
	}
	if !moved {
		t.Error("expected layout to assign non-default coordinates")
	}

	if c.HasOverlappingNodes() {
		t.Error("expected laid-out nodes not to overlap")
	}
}

func TestLayout_CycleDoesNotPanic(t *testing.T) {
	// a -> b -> c -> a, with the back-edge marked as a loop.
	c := &dcanvas.Canvas{
		Nodes: []*dcanvas.Node{
			sized("a", 300, 200),
			sized("b", 300, 200),
			sized("c", 300, 200),
		},
		Edges: []*dcanvas.Edge{
			edge("a", "b"),
			edge("b", "c"),
			{FromNode: "c", ToNode: "a", Kind: dcanvas.KindLoop},
		},
	}

	// Must complete without a panic escaping, and report success.
	if err := Layout(c); err != nil {
		t.Fatalf("Layout on a cyclic graph should not error, got: %v", err)
	}

	if c.HasOverlappingNodes() {
		t.Error("expected laid-out nodes not to overlap for a cyclic graph")
	}

	// Ignoring the marked back-edge keeps the entry node above its successors.
	pos := map[string]int{}
	for _, n := range c.Nodes {
		pos[n.ID] = n.Y
	}
	if pos["a"] >= pos["b"] || pos["a"] >= pos["c"] {
		t.Errorf("entry node should be above its successors: a=%d b=%d c=%d", pos["a"], pos["b"], pos["c"])
	}
}

func TestLayout_MarkedLoop(t *testing.T) {
	// The default drops the only layout edge; full lays the two nodes out.
	build := func() *dcanvas.Canvas {
		return &dcanvas.Canvas{
			Nodes: []*dcanvas.Node{sized("a", 400, 300), sized("b", 400, 300)},
			Edges: []*dcanvas.Edge{{FromNode: "a", ToNode: "b", Kind: dcanvas.KindLoop}},
		}
	}

	cut := build()
	if err := Layout(cut); err != nil {
		t.Fatalf("default no-op should succeed, got: %v", err)
	}
	for _, n := range cut.Nodes {
		if n.X != 0 || n.Y != 0 {
			t.Errorf("default shape should ignore the loop edge and leave %s at origin, got (%d,%d)", n.ID, n.X, n.Y)
		}
	}

	full := build()
	if err := Layout(full, WithShape(ShapeFull)); err != nil {
		t.Fatalf("full layout should succeed, got: %v", err)
	}
	moved := false
	for _, n := range full.Nodes {
		if n.X != 0 || n.Y != 0 {
			moved = true
		}
	}
	if !moved {
		t.Error("full should lay out the loop edge and move at least one node")
	}
	if full.HasOverlappingNodes() {
		t.Error("full layout should not overlap")
	}
}

// Compare public Layout results with a canvas containing just the expected
// layout edges, so the tests do not depend on specific engine coordinates.
func TestLayout_Shapes(t *testing.T) {
	unequal := []*dcanvas.Edge{edge("a", "b"), edge("a", "c"), edge("c", "d"), edge("b", "e"), edge("d", "e")}
	tie := []*dcanvas.Edge{edge("a", "b"), edge("a", "c"), edge("c", "e"), edge("b", "e")}
	shortcut := append([]*dcanvas.Edge{edge("a", "d")}, unequal...)
	detachedCycle := []*dcanvas.Edge{edge("a", "b"), edge("c", "d"), edge("d", "e"), edge("e", "c")}
	backToStart := append([]*dcanvas.Edge{edge("e", "a")}, unequal...)
	// The earliest incoming edge into c is a back-edge. Parallel edges into b
	// count as separate incoming edges, plus a marked loop is always ignored.
	internalCycle := []*dcanvas.Edge{
		edge("e", "c"), edge("a", "c"), edge("a", "b"), edge("a", "b"), edge("c", "e"),
		{FromNode: "e", ToNode: "a", Kind: dcanvas.KindLoop},
	}
	cases := []struct {
		name  string
		shape Shape
		edges []*dcanvas.Edge
		keep  []int
	}{
		{"deepest wins", ShapeDeepestTree, unequal, []int{0, 1, 2, 4}},
		{"depth counts longest path despite shortcut", ShapeDeepestTree, shortcut, []int{1, 2, 3, 5}},
		{"dag also traverses disconnected cycle", ShapeDAG, detachedCycle, []int{0, 1, 2}},
		{"first wins depth tie", ShapeDeepestTree, tie, []int{0, 1, 2}},
		{"first wins despite depth", ShapeFirstTree, unequal, []int{0, 1, 2, 3}},
		{"dag keeps convergence", ShapeDAG, unequal, []int{0, 1, 2, 3, 4}},
		{"dag drops back to start", ShapeDAG, backToStart, []int{1, 2, 3, 4, 5}},
		{"deepest drops back to start", ShapeDeepestTree, backToStart, []int{1, 2, 3, 5}},
		{"first drops back to start", ShapeFirstTree, backToStart, []int{1, 2, 3, 4}},
		{"dag drops internal cycle", ShapeDAG, internalCycle, []int{1, 2, 3, 4}},
		{"deepest rejects back-edge parent", ShapeDeepestTree, internalCycle, []int{1, 2, 4}},
		{"first rejects back-edge parent", ShapeFirstTree, internalCycle, []int{1, 2, 4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := shapeCanvas(tc.edges)
			var keep []*dcanvas.Edge
			for _, i := range tc.keep {
				keep = append(keep, tc.edges[i])
			}
			want := shapeCanvas(keep)
			if err := Layout(want, WithShape(ShapeFull)); err != nil {
				t.Fatal(err)
			}
			if err := Layout(got, WithShape(tc.shape)); err != nil {
				t.Fatal(err)
			}
			if p, q := positions(got), positions(want); !reflect.DeepEqual(p, q) {
				t.Errorf("positions %v, want %v", p, q)
			}
		})
	}
}

// Parallel edges need a boundary assertion: different edge counts can produce
// identical node positions, so coordinates alone do not verify multiplicity.
func TestEdgesForShape_ParallelEdges(t *testing.T) {
	c := shapeCanvas([]*dcanvas.Edge{
		edge("a", "b"), edge("a", "c"), edge("a", "b"), edge("c", "e"),
		{FromNode: "e", ToNode: "a", Kind: dcanvas.KindLoop},
	})
	for _, tc := range []struct {
		name  string
		shape Shape
		want  [][]string
	}{
		{"full", ShapeFull, [][]string{{"a", "b"}, {"a", "c"}, {"a", "b"}, {"c", "e"}, {"e", "a"}}},
		{"dag", ShapeDAG, [][]string{{"a", "b"}, {"a", "c"}, {"a", "b"}, {"c", "e"}}},
		{"deepest tree", ShapeDeepestTree, [][]string{{"a", "b"}, {"a", "c"}, {"c", "e"}}},
		{"first tree", ShapeFirstTree, [][]string{{"a", "b"}, {"a", "c"}, {"c", "e"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := edgesForShape(c, tc.shape); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("layout edges %v, want %v", got, tc.want)
			}
		})
	}
}

func shapeCanvas(edges []*dcanvas.Edge) *dcanvas.Canvas {
	c := &dcanvas.Canvas{Nodes: []*dcanvas.Node{
		sized("a", 400, 300), sized("b", 200, 150), sized("c", 350, 320),
		sized("d", 100, 100), sized("e", 150, 140),
	}}
	for _, e := range edges {
		copy := *e
		c.Edges = append(c.Edges, &copy)
	}
	return c
}

func positions(c *dcanvas.Canvas) [][2]int {
	p := make([][2]int, len(c.Nodes))
	for i, n := range c.Nodes {
		p[i] = [2]int{n.X, n.Y}
	}
	return p
}

// Cyclic with a convergence at e before cycle removal, a marked loop back
// to the start, and an unmarked back-edge to c.
func comparisonCanvas() *dcanvas.Canvas {
	c := shapeCanvas([]*dcanvas.Edge{
		edge("a", "b"), edge("a", "c"), edge("c", "d"),
		{FromNode: "b", ToNode: "e", Kind: dcanvas.KindNormal},
		edge("d", "e"), edge("e", "c"),
		{FromNode: "e", ToNode: "a", Kind: dcanvas.KindLoop},
	})
	c.Nodes = append(c.Nodes, &dcanvas.Node{ID: "isolated", X: 700, Y: 800, Width: 80, Height: 90})
	return c
}

func TestLayout_FullUsesAllCanvasEdges(t *testing.T) {
	c := comparisonCanvas()
	sizes := make(map[string]graph.Size, len(c.Nodes))
	for _, n := range c.Nodes {
		sizes[n.ID] = graph.Size{W: float64(n.Width), H: float64(n.Height)}
	}
	allEdges := graph.EdgeSlice{
		{"a", "b"}, {"a", "c"}, {"c", "d"}, {"b", "e"}, {"d", "e"}, {"e", "c"}, {"e", "a"},
	}
	want := autog.Layout(allEdges, autog.WithNodeSize(sizes), autog.WithLayerSpacing(200),
		autog.WithCycleBreaking(autog.CycleBreakingDepthFirst))
	if err := Layout(c, WithShape(ShapeFull)); err != nil {
		t.Fatal(err)
	}
	byID := make(map[string][2]int, len(want.Nodes))
	for _, n := range want.Nodes {
		byID[n.ID] = [2]int{int(n.X), int(n.Y)}
	}
	for _, n := range c.Nodes[:len(c.Nodes)-1] {
		if got := [2]int{n.X, n.Y}; got != byID[n.ID] {
			t.Errorf("node %s position %v, want %v from the full graph", n.ID, got, byID[n.ID])
		}
	}
}

func TestLayout_DefaultMatchesExplicitControls(t *testing.T) {
	got, want := comparisonCanvas(), comparisonCanvas()
	if err := Layout(got); err != nil {
		t.Fatal(err)
	}
	if err := Layout(want, WithShape(ShapeDeepestTree), WithLayering(LayeringNetworkSimplex),
		WithOrdering(OrderingWeightedMedian), WithAlignment(AlignSinkColoring), WithCycleBreaking(CycleBreakingDFS),
		WithLayerSpacing(200), WithNodeSpacing(60), WithLongEdgeSpacing(0), WithThoroughness(28)); err != nil {
		t.Fatal(err)
	}
	if p, q := positions(got), positions(want); !reflect.DeepEqual(p, q) {
		t.Errorf("positions %v, want explicit defaults %v", p, q)
	}
}

func TestLayout_OnlyPositionsChange(t *testing.T) {
	for _, shape := range []Shape{ShapeFull, ShapeDAG, ShapeDeepestTree, ShapeFirstTree} {
		got, want := comparisonCanvas(), comparisonCanvas()
		if err := Layout(got, WithShape(shape)); err != nil {
			t.Fatal(err)
		}
		if reflect.DeepEqual(positions(got), positions(want)) {
			t.Errorf("shape %v did not reposition any nodes", shape)
		}
		if !reflect.DeepEqual(got.Nodes[len(got.Nodes)-1], want.Nodes[len(want.Nodes)-1]) {
			t.Errorf("shape %v changed the isolated node", shape)
		}
		for i, n := range got.Nodes {
			n.X, n.Y = want.Nodes[i].X, want.Nodes[i].Y
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("shape %v changed more than positions", shape)
		}
	}
}

func TestLayout_EngineControls(t *testing.T) {
	cases := []struct {
		name string
		opt  Option
	}{
		{"network simplex layering", WithLayering(LayeringNetworkSimplex)},
		{"longest path layering", WithLayering(LayeringLongestPath)},
		{"weighted median ordering", WithOrdering(OrderingWeightedMedian)},
		{"no ordering", WithOrdering(OrderingNone)},
		{"sink coloring", WithAlignment(AlignSinkColoring)},
		{"center", WithAlignment(AlignCenter)},
		{"right", WithAlignment(AlignRight)},
		{"network simplex alignment", WithAlignment(AlignNetworkSimplex)},
		{"Brandes-Köpf balanced", WithAlignment(AlignBrandesKoepf)},
		{"Brandes-Köpf bottom right", WithAlignment(AlignBrandesKoepfBottomRight)},
		{"Brandes-Köpf bottom left", WithAlignment(AlignBrandesKoepfBottomLeft)},
		{"Brandes-Köpf top right", WithAlignment(AlignBrandesKoepfTopRight)},
		{"Brandes-Köpf top left", WithAlignment(AlignBrandesKoepfTopLeft)},
		{"DFS cycle breaking", WithCycleBreaking(CycleBreakingDFS)},
		{"greedy cycle breaking", WithCycleBreaking(CycleBreakingGreedy)},
		{"layer spacing", WithLayerSpacing(120)},
		{"node spacing", WithNodeSpacing(80)},
		{"long-edge spacing", WithLongEdgeSpacing(75)},
		{"thoroughness", WithThoroughness(10)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := comparisonCanvas()
			before := positions(c)
			if err := Layout(c, WithShape(ShapeFull), tc.opt); err != nil {
				t.Fatal(err)
			}
			if reflect.DeepEqual(positions(c), before) {
				t.Error("no nodes repositioned")
			}
		})
	}
}

func TestLayout_NoOp(t *testing.T) {
	tests := []struct {
		name   string
		canvas *dcanvas.Canvas
	}{
		{
			name:   "empty graph",
			canvas: &dcanvas.Canvas{},
		},
		{
			name: "nodes but no edges",
			canvas: &dcanvas.Canvas{Nodes: []*dcanvas.Node{
				sized("a", 400, 300),
				sized("b", 200, 150),
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture positions before layout.
			before := make([][2]int, len(tt.canvas.Nodes))
			for i, n := range tt.canvas.Nodes {
				before[i] = [2]int{n.X, n.Y}
			}

			if err := Layout(tt.canvas); err != nil {
				t.Fatalf("no-op layout should return nil, got: %v", err)
			}

			for i, n := range tt.canvas.Nodes {
				if n.X != before[i][0] || n.Y != before[i][1] {
					t.Errorf("node %d moved (%d,%d -> %d,%d); expected no-op",
						i, before[i][0], before[i][1], n.X, n.Y)
				}
			}
		})
	}
}
