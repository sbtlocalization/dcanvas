// SPDX-FileCopyrightText: © 2026 SBT Localization https://sbt.localization.com.ua
// SPDX-FileContributor: Serhii Olendarenko <sergey.olendarenko@gmail.com>
//
// SPDX-License-Identifier: BlueOak-1.0.0

package layout

import "github.com/nulab/autog"

// Layering determines how nodes are assigned to layers.
type Layering int

const (
	LayeringNetworkSimplex Layering = iota
	LayeringLongestPath
)

// Ordering determines how nodes are ordered within a layer.
type Ordering int

const (
	OrderingWeightedMedian Ordering = iota
	OrderingNone
)

// Alignment determines how nodes are positioned within their layers.
type Alignment int

const (
	AlignSinkColoring Alignment = iota
	AlignCenter
	AlignRight
	AlignNetworkSimplex
	AlignBrandesKoepf
	AlignBrandesKoepfBottomRight
	AlignBrandesKoepfBottomLeft
	AlignBrandesKoepfTopRight
	AlignBrandesKoepfTopLeft
)

// CycleBreaking determines how cycles in ShapeFull are resolved for layout.
type CycleBreaking int

const (
	CycleBreakingDFS CycleBreaking = iota
	CycleBreakingGreedy
)

// Option configures Layout.
type Option func(*config)

type config struct {
	shape           Shape
	layering        Layering
	ordering        Ordering
	alignment       Alignment
	cycleBreaking   CycleBreaking
	layerSpacing    float64
	nodeSpacing     float64
	longEdgeSpacing float64
	thoroughness    uint
}

func defaultConfig() config {
	return config{
		shape:           ShapeDeepestTree,
		layering:        LayeringNetworkSimplex,
		ordering:        OrderingWeightedMedian,
		alignment:       AlignSinkColoring,
		cycleBreaking:   CycleBreakingDFS,
		layerSpacing:    200,
		nodeSpacing:     60,
		longEdgeSpacing: 0,
		thoroughness:    28,
	}
}

// WithShape selects the layout graph. The default is ShapeDeepestTree.
func WithShape(v Shape) Option { return func(c *config) { c.shape = v } }

// WithLayering selects layer assignment. The default is LayeringNetworkSimplex.
func WithLayering(v Layering) Option { return func(c *config) { c.layering = v } }

// WithOrdering selects within-layer ordering. The default is OrderingWeightedMedian.
func WithOrdering(v Ordering) Option { return func(c *config) { c.ordering = v } }

// WithAlignment selects node alignment. The default is AlignSinkColoring.
// The current engine's Brandes-Köpf variants do not account for node sizes,
// and AlignNetworkSimplex is slow above a few dozen nodes.
func WithAlignment(v Alignment) Option { return func(c *config) { c.alignment = v } }

// WithCycleBreaking selects how the engine handles cycles under ShapeFull.
// Other shapes are already acyclic. The default is CycleBreakingDFS.
// The randomized greedy variant is not exposed. The current engine can still
// vary positions on reciprocal edges because its cycle prepass is unordered.
func WithCycleBreaking(v CycleBreaking) Option { return func(c *config) { c.cycleBreaking = v } }

// WithLayerSpacing sets the spacing between layers. The default is 200.
func WithLayerSpacing(v float64) Option { return func(c *config) { c.layerSpacing = v } }

// WithNodeSpacing sets the spacing between nodes in a layer. The default is 60.
func WithNodeSpacing(v float64) Option { return func(c *config) { c.nodeSpacing = v } }

// WithLongEdgeSpacing sets the space reserved for an edge crossing an
// intermediate layer. The default is 0; the current engine caps it at the
// tallest node height.
func WithLongEdgeSpacing(v float64) Option { return func(c *config) { c.longEdgeSpacing = v } }

// WithThoroughness sets network simplex thoroughness. The default is 28.
func WithThoroughness(v uint) Option { return func(c *config) { c.thoroughness = v } }

func (c config) engineOptions() []autog.Option {
	layering := autog.LayeringNetworkSimplex
	if c.layering == LayeringLongestPath {
		layering = autog.LayeringLongestPath
	}
	ordering := autog.OrderingWMedian
	if c.ordering == OrderingNone {
		ordering = autog.OrderingNoop
	}
	cycleBreaking := autog.CycleBreakingDepthFirst
	if c.shape == ShapeFull && c.cycleBreaking == CycleBreakingGreedy {
		cycleBreaking = autog.CycleBreakingGreedy
	}

	positioning := autog.PositioningSinkColoring
	switch c.alignment {
	case AlignCenter:
		positioning = autog.PositioningVAlign
	case AlignRight:
		positioning = autog.PositioningPackRight
	case AlignNetworkSimplex:
		positioning = autog.PositioningNetworkSimplex
	case AlignBrandesKoepf, AlignBrandesKoepfBottomRight, AlignBrandesKoepfBottomLeft,
		AlignBrandesKoepfTopRight, AlignBrandesKoepfTopLeft:
		positioning = autog.PositioningBrandesKoepf
	}

	opts := []autog.Option{
		autog.WithLayering(layering),
		autog.WithOrdering(ordering),
		autog.WithPositioning(positioning),
		autog.WithCycleBreaking(cycleBreaking),
		autog.WithLayerSpacing(c.layerSpacing),
		autog.WithNodeSpacing(c.nodeSpacing),
		autog.WithVirtualNodeFixedSize(c.longEdgeSpacing),
		autog.WithNetworkSimplexThoroughness(c.thoroughness),
	}
	// Balanced mode leaves the engine's default (no forced layout) intact.
	switch c.alignment {
	case AlignBrandesKoepfBottomRight:
		opts = append(opts, autog.WithBrandesKoepfLayout(0))
	case AlignBrandesKoepfBottomLeft:
		opts = append(opts, autog.WithBrandesKoepfLayout(1))
	case AlignBrandesKoepfTopRight:
		opts = append(opts, autog.WithBrandesKoepfLayout(2))
	case AlignBrandesKoepfTopLeft:
		opts = append(opts, autog.WithBrandesKoepfLayout(3))
	}
	return opts
}
