package vector

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestVec3Rotate(t *testing.T) {
	x, y, z := Of3(1.0, 0, 0), Of3(0.0, 1, 0), Of3(0.0, 0, 1)
	quarter := math.Pi / 2
	tests := []struct {
		name          string
		v, axis, want Vec3[float64]
	}{
		{"X around Z", x, z, y},
		{"Y around Z", y, z, x.Neg()},
		{"Y around X", y, x, z},
		{"Z around Y", z, y, x},
		{"along the axis", z.Scale(3), z, z.Scale(3)},
		{"a long axis", x, z.Scale(10), y},
		{"a negative axis", x, z.Neg(), y.Neg()},
	}
	for _, tt := range tests {
		if got := tt.v.Rotate(tt.axis, quarter); !got.ApproxEqual(tt.want, 1e-12) {
			t.Errorf("%s: Rotate = %v, want %v", tt.name, got, tt.want)
		}
	}
	v, axis := Of3(1.0, 2, 3), Of3(1.0, 1, 1)
	if got := v.Rotate(axis, 2*math.Pi/3); !got.ApproxEqual(Of3(3.0, 1, 2), 1e-12) {
		t.Errorf("a third of a turn around the diagonal = %v, want the components shifted", got)
	}
	r := v.Rotate(axis, 0.7)
	if !(math.Abs(r.Length()-v.Length()) <= 1e-12) || !(math.Abs(r.Dot(axis)-v.Dot(axis)) <= 1e-12) {
		t.Errorf("Rotate changed the length or the component along the axis: %v", r)
	}
	if !r.Rotate(axis, -0.7).ApproxEqual(v, 1e-12) {
		t.Errorf("rotating back does not return the original")
	}
	if v.Rotate(Vec3[float64]{}, 1) != v {
		t.Errorf("rotating around the zero vector changed the vector")
	}
}

func TestClampLengthAndRounding(t *testing.T) {
	if got := Of2(3.0, 4).ClampLength(2.5); !got.ApproxEqual(Of2(1.5, 2), 1e-12) {
		t.Errorf("Vec2.ClampLength = %v", got)
	}
	if got := Of3(0.0, 3, 4).ClampLength(10); got != Of3(0.0, 3, 4) {
		t.Errorf("ClampLength lengthened a short vector: %v", got)
	}
	if got := Of3(0.0, 3, 4).ClampLength(1); !got.ApproxEqual(Of3(0, 0.6, 0.8), 1e-12) {
		t.Errorf("Vec3.ClampLength = %v", got)
	}
	if got := Of(3.0, 4).ClampLength(-1); !got.Equal(Of(0.0, 0)) {
		t.Errorf("ClampLength with a negative limit = %v, want the zero vector", got)
	}
	short := Of(0.3, 0.4)
	clamped := short.ClampLength(1)
	clamped[0] = 9
	if short[0] != 0.3 {
		t.Errorf("VecN.ClampLength returned its receiver's storage")
	}
	if got := Of(math.NaN(), 1).ClampLength(1); !math.IsNaN(got[0]) {
		t.Errorf("ClampLength of a NaN vector = %v", got)
	}

	v := Of3(1.5, -1.5, 2.4)
	if v.Floor() != Of3(1.0, -2, 2) || v.Ceil() != Of3(2.0, -1, 3) || v.Round() != Of3(2.0, -2, 2) {
		t.Errorf("rounding %v = %v, %v, %v", v, v.Floor(), v.Ceil(), v.Round())
	}
	if got := Of2(1.5, -0.5).Floor(); got != Of2(1.0, -1) {
		t.Errorf("Vec2.Floor = %v", got)
	}
	if Of2(1.5, -0.5).Ceil() != Of2(2.0, 0) || Of2(2.5, -0.5).Round() != Of2(3.0, -1) {
		t.Errorf("Vec2 rounding is wrong")
	}
	// An integer that float64 cannot hold exactly must come through unchanged.
	big := int64(1<<62 + 1)
	if got := Of2(big, -big); got.Floor() != got || got.Ceil() != got || got.Round() != got {
		t.Errorf("rounding changed an integer vector")
	}
	if got := Of(big).Round(); got[0] != big {
		t.Errorf("VecN.Round changed an integer: %d", got[0])
	}
	if got := Of3[float32](1.5, 2.5, -0.4).Round(); got != Of3[float32](2, 3, -0) {
		t.Errorf("float32 rounding = %v", got)
	}
}

func TestInPlace(t *testing.T) {
	v := Of(1, 2, 3)
	if got := v.AddInPlace(Of(10, 20, 30)); !v.Equal(Of(11, 22, 33)) || &got[0] != &v[0] {
		t.Errorf("AddInPlace = %v, or it did not return its receiver", v)
	}
	v.SubInPlace(Of(1, 2, 3)).ScaleInPlace(2)
	if !v.Equal(Of(20, 40, 60)) {
		t.Errorf("after SubInPlace and ScaleInPlace: %v", v)
	}
	if allocs := testing.AllocsPerRun(10, func() { v.AddInPlace(v).ScaleInPlace(1) }); allocs != 0 {
		t.Errorf("the in-place methods allocate %v times", allocs)
	}
	for name, f := range map[string]func(){
		"AddInPlace": func() { v.AddInPlace(Of(1)) },
		"SubInPlace": func() { v.SubInPlace(Of(1)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s with mismatched dimensions did not panic", name)
				}
			}()
			f()
		}()
	}
}

func TestVec3AgreesWithVecN(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	coord := func() float64 { return math.Round((r.Float64()*20-10)*4) / 4 }
	same := func(a, b []float64) bool {
		for i := range a {
			if !(math.Abs(a[i]-b[i]) <= 1e-9) {
				return false
			}
		}
		return true
	}
	v3s := func(v Vec3[float64]) []float64 { return []float64{v.X, v.Y, v.Z} }
	for range 500 {
		a, b := Of3(coord(), coord(), coord()), Of3(coord(), coord(), coord())
		an, bn := a.ToN(), b.ToN()
		tt, limit := r.Float64(), r.Float64()*10
		pairs := []struct {
			name      string
			got, want []float64
		}{
			{"Normalize", v3s(a.Normalize()), an.Normalize()},
			{"Project", v3s(a.Project(b)), an.Project(bn)},
			{"Lerp", v3s(a.Lerp(b, tt)), an.Lerp(bn, tt)},
			{"ClampLength", v3s(a.ClampLength(limit)), an.ClampLength(limit)},
			{"Floor", v3s(a.Floor()), an.Floor()},
			{"Ceil", v3s(a.Ceil()), an.Ceil()},
			{"Round", v3s(a.Round()), an.Round()},
			{"Length etc.", []float64{a.Length(), a.Distance(b), a.AngleTo(b)}, []float64{an.Length(), an.Distance(bn), an.AngleTo(bn)}},
		}
		for _, p := range pairs {
			if !same(p.got, p.want) {
				t.Fatalf("%s of %v and %v: Vec3 gives %v, VecN gives %v", p.name, a, b, p.got, p.want)
			}
		}
		if an.ToVec3() != a {
			t.Fatalf("ToVec3(ToN(%v)) = %v", a, an.ToVec3())
		}
	}
}
