package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places.

import (
	"github.com/t1sk3/go-utils/geometry/vector"
)

func vectorSection(vel vector.Vec2[float64], dt float64, a, b, c vector.Vec3[float64]) {
	pos := vector.Of2(1.0, 2.0) // Vec2[float64]{X: 1, Y: 2}
	pos = pos.Add(vel.Scale(dt))
	normal := a.Sub(b).Cross(c.Sub(b)).Normalize() // Vec3
	_, _ = pos, normal
}

var _ = []any{vectorSection}
