// SPDX-FileCopyrightText: © 2026 SBT Localization https://sbt.localization.com.ua
// SPDX-FileContributor: Serhii Olendarenko <sergey.olendarenko@gmail.com>
//
// SPDX-License-Identifier: BlueOak-1.0.0

package layout

import "github.com/sbtlocalization/dcanvas"

// Shape determines which canvas edges participate in layout.
type Shape int

const (
	// ShapeDeepestTree removes cycles and keeps the deepest parent at each
	// convergence, breaking depth ties by document edge order. This is the default.
	ShapeDeepestTree Shape = iota
	// ShapeFull keeps all edges, including marked loops.
	ShapeFull
	// ShapeDAG removes marked loops and DFS back-edges, keeping convergences.
	ShapeDAG
	// ShapeFirstTree removes cycles and keeps the first incoming edge at each
	// convergence in document edge order.
	ShapeFirstTree
)

func edgesForShape(c *dcanvas.Canvas, shape Shape) [][]string {
	var dropped []bool
	if shape != ShapeFull {
		dropped = shapeExclusions(c, shape)
	}

	edges := make([][]string, 0, len(c.Edges))
	for i, e := range c.Edges {
		if dropped == nil || !dropped[i] {
			edges = append(edges, []string{e.FromNode, e.ToNode})
		}
	}
	return edges
}

func shapeExclusions(c *dcanvas.Canvas, shape Shape) []bool {
	// Index by document position so parallel edges remain distinct.
	dropped := make([]bool, len(c.Edges))
	outgoing := make(map[string][]int)
	hasIncoming := make(map[string]bool)
	for i, e := range c.Edges {
		if e.Kind == dcanvas.KindLoop {
			dropped[i] = true
			continue
		}
		outgoing[e.FromNode] = append(outgoing[e.FromNode], i)
		hasIncoming[e.ToNode] = true
	}

	start := c.Nodes[0].ID
	for _, n := range c.Nodes {
		if !hasIncoming[n.ID] {
			start = n.ID
			break
		}
	}

	const (
		active = iota + 1
		finished
	)
	visited := make(map[string]int, len(c.Nodes))
	var postorder []string
	var visit func(string)
	visit = func(id string) {
		visited[id] = active
		for _, i := range outgoing[id] {
			to := c.Edges[i].ToNode
			switch visited[to] {
			case active:
				dropped[i] = true
			case 0:
				visit(to)
			}
		}
		visited[id] = finished
		postorder = append(postorder, id)
	}
	visit(start)
	for _, n := range c.Nodes {
		if visited[n.ID] == 0 {
			visit(n.ID)
		}
	}
	// Layout accepts unvalidated canvases too; cover any remaining endpoints.
	for i, e := range c.Edges {
		if !dropped[i] && visited[e.FromNode] == 0 {
			visit(e.FromNode)
		}
	}

	if shape == ShapeDeepestTree || shape == ShapeFirstTree {
		var depthRank map[string]int
		if shape == ShapeDeepestTree {
			// Reverse DFS postorder is topological once the back-edges are gone.
			// Rank is depth plus one; unreachable sources have rank zero.
			depthRank = map[string]int{start: 1}
			for i := len(postorder) - 1; i >= 0; i-- {
				from := postorder[i]
				if depthRank[from] == 0 {
					continue
				}
				for _, j := range outgoing[from] {
					if !dropped[j] {
						to := c.Edges[j].ToNode
						depthRank[to] = max(depthRank[to], depthRank[from]+1)
					}
				}
			}
		}

		parent := make(map[string]int)
		for i, e := range c.Edges {
			if dropped[i] {
				continue
			}
			if prev, ok := parent[e.ToNode]; ok {
				if shape == ShapeFirstTree || depthRank[e.FromNode] <= depthRank[c.Edges[prev].FromNode] {
					dropped[i] = true
					continue
				}
				dropped[prev] = true
			}
			parent[e.ToNode] = i
		}
	}

	return dropped
}
