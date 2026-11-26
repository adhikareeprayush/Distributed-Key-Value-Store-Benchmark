package bench

import (
	"fmt"
	"math"
	"math/rand"
)

// KeyChooser picks record indexes in [0, n).
type KeyChooser interface {
	Next(r *rand.Rand) int
}

// NewKeyChooser returns the generator YCSB's CoreWorkload uses for
// requestdistribution: "uniform", "zipfian" (YCSB's zipfian is the scrambled
// variant), or "zipfian_unscrambled" (hot keys are the lowest indexes).
func NewKeyChooser(dist string, n int, theta float64) (KeyChooser, error) {
	switch dist {
	case "uniform":
		return uniformChooser{n}, nil
	case "zipfian":
		return NewScrambledZipfian(n, theta), nil
	case "zipfian_unscrambled":
		return NewZipfian(n, theta), nil
	}
	return nil, fmt.Errorf("unsupported request_distribution %q", dist)
}

type uniformChooser struct{ n int }

func (u uniformChooser) Next(r *rand.Rand) int { return r.Intn(u.n) }

// Zipfian is YCSB's ZipfianGenerator: the algorithm of Gray et al., "Quickly
// generating billion-record synthetic databases" (SIGMOD 1994). Item i (0-based)
// is drawn with probability proportional to 1/(i+1)^theta.
type Zipfian struct {
	items             int64
	theta, alpha, eta float64
	zetan, zeta2theta float64
	half              float64 // 1 + 0.5^theta
}

func newZipfian(items int64, theta, zetan float64) *Zipfian {
	z := &Zipfian{items: items, theta: theta, zetan: zetan}
	z.zeta2theta = zeta(2, theta)
	z.alpha = 1.0 / (1.0 - theta)
	z.eta = (1 - math.Pow(2.0/float64(items), 1-theta)) / (1 - z.zeta2theta/zetan)
	z.half = 1.0 + math.Pow(0.5, theta)
	return z
}

func NewZipfian(n int, theta float64) *Zipfian {
	return newZipfian(int64(n), theta, zeta(int64(n), theta))
}

func (z *Zipfian) next64(r *rand.Rand) int64 {
	u := r.Float64()
	uz := u * z.zetan
	if uz < 1.0 {
		return 0
	}
	if uz < z.half {
		return 1
	}
	v := int64(float64(z.items) * math.Pow(z.eta*u-z.eta+1, z.alpha))
	return min(v, z.items-1)
}

func (z *Zipfian) Next(r *rand.Rand) int { return int(z.next64(r)) }

// ScrambledZipfian is YCSB's ScrambledZipfianGenerator: draw from a Zipfian
// over a fixed 10^10-item space and hash the result into [0, n) with FNV-1a, so
// popular keys are scattered rather than clustered at low indexes.
type ScrambledZipfian struct {
	gen *Zipfian
	n   int64
}

const (
	scrambledItemCount = 10_000_000_000
	usedZipfianTheta   = 0.99
	// zeta(10^10, 0.99), precomputed by YCSB (ScrambledZipfianGenerator.ZETAN).
	scrambledZetan = 26.46902820178302
)

func NewScrambledZipfian(n int, theta float64) *ScrambledZipfian {
	zetan := scrambledZetan
	if theta != usedZipfianTheta {
		zetan = zetaApprox(scrambledItemCount, theta)
	}
	return &ScrambledZipfian{gen: newZipfian(scrambledItemCount, theta, zetan), n: int64(n)}
}

func (s *ScrambledZipfian) Next(r *rand.Rand) int {
	return int(fnvHash64(s.gen.next64(r)) % s.n)
}

// zeta returns sum_{i=1..n} 1/i^theta.
func zeta(n int64, theta float64) float64 {
	var sum float64
	for i := int64(1); i <= n; i++ {
		sum += 1 / math.Pow(float64(i), theta)
	}
	return sum
}

// zetaApprox sums the first 10^6 terms exactly and integrates the tail
// (Euler–Maclaurin, error far below the generator's sampling noise).
func zetaApprox(n int64, theta float64) float64 {
	const exact = 1_000_000
	if n <= exact {
		return zeta(n, theta)
	}
	a, b := float64(exact)+0.5, float64(n)+0.5
	tail := (math.Pow(b, 1-theta) - math.Pow(a, 1-theta)) / (1 - theta)
	return zeta(exact, theta) + tail
}

// fnvHash64 is YCSB's Utils.fnvhash64 (FNV-1a over the 8 little-endian bytes,
// absolute value of the signed result).
func fnvHash64(val int64) int64 {
	const (
		offset64 = 0xcbf29ce484222325
		prime64  = 1099511628211
	)
	hash := uint64(offset64)
	for i := 0; i < 8; i++ {
		hash ^= uint64(val & 0xff)
		hash *= prime64
		val >>= 8
	}
	h := int64(hash)
	if h < 0 {
		h = -h
	}
	return h
}
