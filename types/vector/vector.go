// Package vector provides Euclidean vectors over any real number type: VecN, a vector
// of any dimension, and Vec2, Vec3 and Vec4, fixed-size vectors with X, Y, Z and W
// fields.
//
// All four are value types. Every operation returns a new vector and leaves its
// receiver unchanged, so vectors can be shared freely; the one exception is VecN's
// AddInPlace, SubInPlace and ScaleInPlace, which change v to avoid allocating. Vec2,
// Vec3 and Vec4 are small comparable structs that never allocate and can be used as
// map keys; VecN is a slice, so it can be indexed, ranged over and passed to the
// slices package.
//
// The element type T can be any integer or floating-point type. Arithmetic (Add, Sub,
// Scale, Dot, Cross, ...) stays in T. Operations that are only defined over the reals
// (Length, Distance, AngleTo, ...) return float64, and operations that produce a
// vector from a real-valued computation (Normalize, Lerp, Project, Rotate, ...)
// convert the result back to T, which truncates toward zero for integer types. To
// work with an integer vector in floating point, convert it first:
//
//	grid := vector.Of2(3, 4)                           // Vec2[int]
//	dir := vector.Convert2[float64](grid).Normalize()  // (0.6, 0.8)
//
// Go has no subtyping, so Vec2, Vec3 and Vec4 are separate types rather than kinds of
// VecN. They share most methods, with Cross and Rotate for Vec2 and Vec3 only and Perp
// and Angle for Vec2 only, and convert to and from VecN with ToN, ToVec2, ToVec3 and
// ToVec4. Extend adds a dimension (Vec3.Extend gives a Vec4, as for homogeneous
// coordinates), and Vec4.XYZ drops W.
//
// Operations that combine two VecN values panic if their dimensions differ.
// Dividing integer vectors by zero panics, as it does for plain integers.
package vector

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/t1sk3/go-utils/types/constraints"
)

// VecN is a vector of any dimension. Its dimension is its length.
//
// Methods that combine two vectors panic if their dimensions differ. A nil VecN is
// the zero-dimensional vector.
//
// Like any slice, a copied VecN shares its elements: assigning v[i] is seen through
// every copy. The methods never write to their receiver or argument; use Clone for a
// copy you can change independently.
type VecN[T constraints.Number] []T

// Of returns a vector with the given components. It copies them, so changing the
// slice passed as xs... does not change the vector.
func Of[T constraints.Number](xs ...T) VecN[T] {
	return VecN[T](slices.Clone(xs))
}

// Zero returns the n-dimensional zero vector.
func Zero[T constraints.Number](n int) VecN[T] {
	return make(VecN[T], n)
}

// Fill returns an n-dimensional vector with every component set to x.
func Fill[T constraints.Number](n int, x T) VecN[T] {
	v := make(VecN[T], n)
	for i := range v {
		v[i] = x
	}
	return v
}

// Unit returns the n-dimensional standard basis vector e_i: 1 at index i and 0
// elsewhere. It panics unless 0 <= i < n.
func Unit[T constraints.Number](n, i int) VecN[T] {
	v := make(VecN[T], n)
	v[i] = 1
	return v
}

// Convert returns v with each component converted to U.
func Convert[U, T constraints.Number](v VecN[T]) VecN[U] {
	if v == nil {
		return nil
	}
	out := make(VecN[U], len(v))
	for i, x := range v {
		out[i] = U(x)
	}
	return out
}

// Dim returns the number of components.
func (v VecN[T]) Dim() int { return len(v) }

// Clone returns a copy of v that does not share storage with it.
func (v VecN[T]) Clone() VecN[T] { return slices.Clone(v) }

// Add returns v + o.
func (v VecN[T]) Add(o VecN[T]) VecN[T] {
	return v.zip(o, func(a, b T) T { return a + b })
}

// Sub returns v - o.
func (v VecN[T]) Sub(o VecN[T]) VecN[T] {
	return v.zip(o, func(a, b T) T { return a - b })
}

// Mul returns the component-wise (Hadamard) product of v and o.
func (v VecN[T]) Mul(o VecN[T]) VecN[T] {
	return v.zip(o, func(a, b T) T { return a * b })
}

// Div returns the component-wise quotient of v and o.
func (v VecN[T]) Div(o VecN[T]) VecN[T] {
	return v.zip(o, func(a, b T) T { return a / b })
}

// Scale returns v multiplied by the scalar s.
func (v VecN[T]) Scale(s T) VecN[T] {
	return v.mapc(func(a T) T { return a * s })
}

// DivScalar returns v divided by the scalar s.
func (v VecN[T]) DivScalar(s T) VecN[T] {
	return v.mapc(func(a T) T { return a / s })
}

// Neg returns -v. For unsigned T the components wrap around, as unary minus does.
func (v VecN[T]) Neg() VecN[T] {
	return v.mapc(func(a T) T { return -a })
}

// Abs returns v with every component replaced by its absolute value. The smallest
// value of a signed integer type has no positive counterpart and stays as it is, as
// with unary minus.
func (v VecN[T]) Abs() VecN[T] {
	return v.mapc(abs[T])
}

// Min returns the component-wise minimum of v and o.
func (v VecN[T]) Min(o VecN[T]) VecN[T] {
	return v.zip(o, func(a, b T) T { return min(a, b) })
}

// Max returns the component-wise maximum of v and o.
func (v VecN[T]) Max(o VecN[T]) VecN[T] {
	return v.zip(o, func(a, b T) T { return max(a, b) })
}

// Clamp returns v with every component limited to the range given by the matching
// components of lo and hi.
func (v VecN[T]) Clamp(lo, hi VecN[T]) VecN[T] {
	return v.Max(lo).Min(hi)
}

// Sum returns the sum of the components.
func (v VecN[T]) Sum() T {
	var s T
	for _, x := range v {
		s += x
	}
	return s
}

// Dot returns the dot product of v and o.
func (v VecN[T]) Dot(o VecN[T]) T {
	mustMatch(len(v), len(o))
	var s T
	for i := range v {
		s += v[i] * o[i]
	}
	return s
}

// LengthSquared returns the squared Euclidean length of v, v·v. It avoids the square
// root of Length and stays in T, so it suits comparing lengths.
func (v VecN[T]) LengthSquared() T { return v.Dot(v) }

// Length returns the Euclidean length (magnitude) of v.
func (v VecN[T]) Length() float64 {
	var n norm
	for _, x := range v {
		n.add(float64(x))
	}
	return n.value()
}

// DistanceSquared returns the squared Euclidean distance between v and o.
func (v VecN[T]) DistanceSquared(o VecN[T]) T {
	mustMatch(len(v), len(o))
	var s T
	for i := range v {
		d := v[i] - o[i]
		s += d * d
	}
	return s
}

// Distance returns the Euclidean distance between v and o.
func (v VecN[T]) Distance(o VecN[T]) float64 {
	mustMatch(len(v), len(o))
	var n norm
	for i := range v {
		n.add(float64(v[i]) - float64(o[i]))
	}
	return n.value()
}

// Normalize returns the unit vector pointing in the same direction as v. The zero
// vector has no direction, so it is returned unchanged.
func (v VecN[T]) Normalize() VecN[T] {
	l := v.Length()
	if l == 0 {
		return v.Clone()
	}
	return v.mapc(func(a T) T { return T(float64(a) / l) })
}

// Lerp returns the linear interpolation between v (at t = 0) and o (at t = 1).
// Values of t outside [0, 1] extrapolate.
func (v VecN[T]) Lerp(o VecN[T], t float64) VecN[T] {
	return v.zip(o, func(a, b T) T { return lerp(a, b, t) })
}

// Slerp returns the spherical interpolation between v (at t = 0) and o (at t = 1): the
// direction turns at a constant rate along the arc between them, and the length changes
// linearly. Lerp cuts straight across instead, which shortens the vector on the way.
// When the arc is not defined, because either vector is zero or they point the same or
// opposite ways, Slerp returns Lerp.
func (v VecN[T]) Slerp(o VecN[T], t float64) VecN[T] {
	mustMatch(len(v), len(o))
	la, lb := v.Length(), o.Length()
	var cos float64
	if la != 0 && lb != 0 {
		for i := range v {
			cos += (float64(v[i]) / la) * (float64(o[i]) / lb)
		}
	}
	ka, kb, ok := slerpWeights(cos, la, lb, t)
	if !ok {
		return v.Lerp(o, t)
	}
	return v.zip(o, func(a, b T) T { return T(ka*float64(a) + kb*float64(b)) })
}

// ClampLength returns v shortened to length limit if it is longer, keeping its
// direction, and v itself otherwise.
func (v VecN[T]) ClampLength(limit float64) VecN[T] {
	k, ok := clampScale(v.Length(), limit)
	if !ok {
		return v.Clone()
	}
	return v.mapc(func(a T) T { return T(float64(a) * k) })
}

// Floor returns v with every component rounded down. Integer vectors are unchanged.
func (v VecN[T]) Floor() VecN[T] {
	return v.mapc(func(a T) T { return roundWith(a, math.Floor) })
}

// Ceil returns v with every component rounded up. Integer vectors are unchanged.
func (v VecN[T]) Ceil() VecN[T] {
	return v.mapc(func(a T) T { return roundWith(a, math.Ceil) })
}

// Round returns v with every component rounded to the nearest integer, halves away
// from zero. Integer vectors are unchanged.
func (v VecN[T]) Round() VecN[T] {
	return v.mapc(func(a T) T { return roundWith(a, math.Round) })
}

// AddInPlace adds o to v, changing v itself, and returns v. Unlike Add it allocates
// nothing, which matters in loops over large vectors. The other methods never change
// their receiver; only the InPlace ones do.
func (v VecN[T]) AddInPlace(o VecN[T]) VecN[T] {
	mustMatch(len(v), len(o))
	for i := range v {
		v[i] += o[i]
	}
	return v
}

// SubInPlace subtracts o from v, changing v itself, and returns v.
func (v VecN[T]) SubInPlace(o VecN[T]) VecN[T] {
	mustMatch(len(v), len(o))
	for i := range v {
		v[i] -= o[i]
	}
	return v
}

// ScaleInPlace multiplies v by the scalar s, changing v itself, and returns v.
func (v VecN[T]) ScaleInPlace(s T) VecN[T] {
	for i := range v {
		v[i] *= s
	}
	return v
}

// ToVec4 returns v as a Vec4. It panics unless v has dimension 4.
func (v VecN[T]) ToVec4() Vec4[T] {
	mustMatch(len(v), 4)
	return Vec4[T]{v[0], v[1], v[2], v[3]}
}

// AngleTo returns the angle between v and o in radians, in [0, π]. It returns 0 if
// either vector is zero.
func (v VecN[T]) AngleTo(o VecN[T]) float64 {
	mustMatch(len(v), len(o))
	la, lb := v.Length(), o.Length()
	var cos float64
	if la != 0 && lb != 0 {
		for i := range v {
			cos += (float64(v[i]) / la) * (float64(o[i]) / lb)
		}
	}
	return angle(cos, la, lb)
}

// Project returns the projection of v onto o: the component of v that points along
// o. Projecting onto the zero vector gives the zero vector.
func (v VecN[T]) Project(o VecN[T]) VecN[T] {
	mustMatch(len(v), len(o))
	var num, den float64
	for i := range v {
		num += float64(v[i]) * float64(o[i])
		den += float64(o[i]) * float64(o[i])
	}
	if den == 0 && o.IsZero() {
		return Zero[T](len(v))
	}
	k := num / den
	if !directRatio(num, den) {
		la, lb := v.Length(), o.Length()
		var cos float64
		if la != 0 && lb != 0 {
			for i := range v {
				cos += (float64(v[i]) / la) * (float64(o[i]) / lb)
			}
		}
		k = projFallback(la, lb, cos)
	}
	return o.mapc(func(a T) T { return T(float64(a) * k) })
}

// Reflect returns v reflected off a surface with normal n, v - 2(v·n)n. The normal
// must have unit length.
func (v VecN[T]) Reflect(n VecN[T]) VecN[T] {
	return v.Sub(n.Scale(2 * v.Dot(n)))
}

// IsZero reports whether every component is zero.
func (v VecN[T]) IsZero() bool {
	for _, x := range v {
		if x != 0 {
			return false
		}
	}
	return true
}

// Equal reports whether v and o have the same dimension and components.
func (v VecN[T]) Equal(o VecN[T]) bool { return slices.Equal(v, o) }

// ApproxEqual reports whether v and o have the same dimension and every pair of
// components differs by at most eps.
func (v VecN[T]) ApproxEqual(o VecN[T], eps float64) bool {
	if len(v) != len(o) {
		return false
	}
	for i := range v {
		if !approx(v[i], o[i], eps) {
			return false
		}
	}
	return true
}

// ToVec2 returns v as a Vec2. It panics unless v has dimension 2.
func (v VecN[T]) ToVec2() Vec2[T] {
	mustMatch(len(v), 2)
	return Vec2[T]{v[0], v[1]}
}

// ToVec3 returns v as a Vec3. It panics unless v has dimension 3.
func (v VecN[T]) ToVec3() Vec3[T] {
	mustMatch(len(v), 3)
	return Vec3[T]{v[0], v[1], v[2]}
}

// String formats v as "(x1, x2, ..., xn)".
func (v VecN[T]) String() string {
	var b strings.Builder
	b.WriteByte('(')
	for i, x := range v {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprint(&b, x)
	}
	b.WriteByte(')')
	return b.String()
}

func (v VecN[T]) mapc(f func(T) T) VecN[T] {
	if v == nil {
		return nil
	}
	out := make(VecN[T], len(v))
	for i, x := range v {
		out[i] = f(x)
	}
	return out
}

func (v VecN[T]) zip(o VecN[T], f func(a, b T) T) VecN[T] {
	mustMatch(len(v), len(o))
	if v == nil {
		return nil
	}
	out := make(VecN[T], len(v))
	for i := range v {
		out[i] = f(v[i], o[i])
	}
	return out
}

func mustMatch(a, b int) {
	if a != b {
		panic(fmt.Sprintf("vector: dimension mismatch: %d != %d", a, b))
	}
}

// norm accumulates a Euclidean length the way math.Hypot does for two components:
// it keeps the largest magnitude seen as a scale and sums the squares of the scaled
// components, so squaring cannot overflow to +Inf or underflow to 0 while the length
// itself is representable.
//
// Like math.Hypot, an infinite component makes the length +Inf even if another
// component is NaN; otherwise a NaN component makes it NaN.
type norm struct {
	scale, sum float64
	inf        bool
}

func (n *norm) add(x float64) {
	x = math.Abs(x)
	switch {
	case math.IsInf(x, 1):
		// Kept apart from scale: dividing one infinity by another would give NaN.
		n.inf = true
	case x == 0:
	case math.IsNaN(x) || math.IsNaN(n.scale):
		n.scale = math.NaN()
	case x > n.scale:
		r := n.scale / x
		n.sum = 1 + n.sum*r*r
		n.scale = x
	default:
		r := x / n.scale
		n.sum += r * r
	}
}

func (n *norm) value() float64 {
	if n.inf {
		return math.Inf(1)
	}
	return n.scale * math.Sqrt(n.sum)
}

// hypot3 returns the length of (x, y, z) without the overflow and underflow that
// squaring the components directly would cause.
func hypot3(x, y, z float64) float64 {
	return math.Hypot(math.Hypot(x, y), z)
}

func abs[T constraints.Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func lerp[T constraints.Number](a, b T, t float64) T {
	fa := float64(a)
	return T(fa + (float64(b)-fa)*t)
}

func approx[T constraints.Number](a, b T, eps float64) bool {
	return math.Abs(float64(a)-float64(b)) <= eps
}

// directRatio reports whether num/den, with num = v·o and den = o·o computed directly,
// gives the projection factor accurately: neither may have overflowed or lost
// precision to underflow. Project uses that exact formula whenever it can, which keeps
// integer projections from truncating 2 to 1.999..., and otherwise projFallback.
func directRatio(num, den float64) bool {
	const lo, hi = 0x1p-900, 0x1p900
	a := math.Abs(num)
	return (a == 0 || lo <= a && a <= hi) && lo <= den && den <= hi
}

// projFallback returns the projection factor from the lengths la and lb and the cosine
// of the angle (see unitDot), which stays accurate at any scale. It is 0 if lb is 0.
func projFallback(la, lb, cos float64) float64 {
	if lb == 0 {
		return 0
	}
	return la / lb * cos
}

// angle returns the angle between two vectors with lengths la and lb whose cosine is
// cos (see unitDot), clamped against rounding error, or 0 when either length is 0.
func angle(cos, la, lb float64) float64 {
	if la == 0 || lb == 0 {
		return 0
	}
	return math.Acos(max(-1, min(1, cos)))
}

// isInteger reports whether T is an integer type, by checking whether it can hold a
// fraction.
func isInteger[T constraints.Number]() bool {
	half := 0.5
	return T(half) == 0
}

// roundWith applies f, one of math.Floor, math.Ceil and math.Round, to x. Integers are
// returned as they are, without the detour through float64 that would lose precision
// for large values.
func roundWith[T constraints.Number](x T, f func(float64) float64) T {
	if isInteger[T]() {
		return x
	}
	return T(f(float64(x)))
}

// clampScale returns the factor that shortens a vector of the given length to at most
// limit, and false if it is already short enough. A negative limit counts as zero.
func clampScale(length, limit float64) (float64, bool) {
	limit = max(limit, 0)
	if !(length > limit) {
		return 0, false
	}
	return limit / length, true
}

// unitDot returns the dot product of a/la and b/lb, the cosine of the angle between
// two vectors with components a and b and lengths la and lb. Dividing each component
// first keeps it from overflowing, as a·b would for components near 1e155. It returns
// 0 if either length is 0.
func unitDot(a, b []float64, la, lb float64) float64 {
	if la == 0 || lb == 0 {
		return 0
	}
	var cos float64
	for i := range a {
		cos += (a[i] / la) * (b[i] / lb)
	}
	return cos
}

// slerpWeights returns the weights ka and kb with which Slerp combines two vectors of
// lengths la and lb, the cosine of whose angle is cos (see unitDot): the result is
// ka*v + kb*o. It reports false when the direction of the result is not defined, which
// is when either vector is zero or they point the same or opposite ways; callers then
// fall back to Lerp.
func slerpWeights(cos, la, lb, t float64) (ka, kb float64, ok bool) {
	if la == 0 || lb == 0 {
		return 0, 0, false
	}
	omega := math.Acos(max(-1, min(1, cos)))
	sin := math.Sin(omega)
	if sin < 1e-9 {
		return 0, 0, false
	}
	length := la + (lb-la)*t
	return length * math.Sin((1-t)*omega) / sin / la, length * math.Sin(t*omega) / sin / lb, true
}
