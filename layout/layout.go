// SPDX-FileCopyrightText: © 2026 SBT Localization https://sbt.localization.com.ua
// SPDX-FileContributor: Serhii Olendarenko <sergey.olendarenko@gmail.com>
//
// SPDX-License-Identifier: BlueOak-1.0.0

// Package layout assigns positions to a dCanvas graph with a generic layered
// auto-layout.
//
// It is a separate package from dcanvas so that the core format library (types,
// IO, preservation) carries no third-party dependency: the layout engine
// (currently github.com/nulab/autog) is quarantined here behind an
// engine-neutral boundary. The public API exposes no engine types, so the
// engine can be replaced later without breaking callers.
package layout

import (
	"fmt"

	"github.com/nulab/autog"
	"github.com/nulab/autog/graph"
	"github.com/sbtlocalization/dcanvas"
)

// Layout assigns positions to the canvas's nodes with a generic layered
// auto-layout. It reads node Width/Height and edge FromNode/ToNode, and writes
// back only each node's X and Y.
//
// The default shape is ShapeDeepestTree; see WithShape for alternatives.
//
// Layout is a best-effort, optional operation: a canvas can be encoded with
// hand-set positions without ever calling it. An empty graph, or one with no
// layout edges (e.g. every edge cut as a loop), is a no-op that leaves
// positions untouched and returns nil — a success, not a failure. A genuine
// layout failure (the underlying engine panicking on malformed input) is
// returned as an error rather than silently swallowed, so a caller whose
// primary job is layout (the CLI) can report it instead of claiming success
// while nothing moved. Nodes not referenced by any layout edge are left where
// they are (autog only places connected nodes).
func Layout(c *dcanvas.Canvas, opts ...Option) (err error) {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}

	if len(c.Nodes) == 0 {
		return nil
	}

	// Index nodes by id so results can be written back, and build per-node
	// sizes for the layout engine.
	nodesByID := make(map[string]*dcanvas.Node, len(c.Nodes))
	sizes := make(map[string]graph.Size, len(c.Nodes))
	for _, n := range c.Nodes {
		nodesByID[n.ID] = n
		sizes[n.ID] = graph.Size{W: float64(n.Width), H: float64(n.Height)}
	}

	layoutEdges := edgesForShape(c, cfg.shape)
	if len(layoutEdges) == 0 {
		return nil // nothing to lay out; leave positions as-is
	}

	// autog can panic on malformed input; convert that into an error rather than
	// letting it escape or silently discarding a failed layout.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("layout: engine failed: %v", r)
		}
	}()

	engineOptions := append(cfg.engineOptions(), autog.WithNodeSize(sizes))
	res := autog.Layout(graph.EdgeSlice(layoutEdges), engineOptions...)
	for _, n := range res.Nodes {
		if cn, ok := nodesByID[n.ID]; ok {
			cn.X = int(n.X)
			cn.Y = int(n.Y)
		}
	}
	return nil
}
