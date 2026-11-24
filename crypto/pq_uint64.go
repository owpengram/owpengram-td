package crypto

import (
	"io"
	"math/big"
	"math/bits"
)

// decomposePQ64 factors a 64-bit pq with Pollard-Brent rho in native uint64
// arithmetic. The pq Telegram-style servers send always fits in 64 bits, and
// the bit-by-bit math/big loop in DecomposePQ needs ~300ms for one; this takes
// well under a millisecond. ok is false when no factor was found (prime or
// tiny input), and the caller falls back to the math/big implementation.
func decomposePQ64(n uint64, randSource io.Reader) (p, q uint64, ok bool) {
	if n < 4 {
		return 0, 0, false
	}
	if n%2 == 0 {
		return 2, n / 2, true
	}
	var seed [16]byte
	for attempt := 0; attempt < 64; attempt++ {
		if _, err := io.ReadFull(randSource, seed[:]); err != nil {
			return 0, 0, false
		}
		y := (uint64(seed[0]) | uint64(seed[1])<<8 | uint64(seed[2])<<16 | uint64(seed[3])<<24 |
			uint64(seed[4])<<32 | uint64(seed[5])<<40 | uint64(seed[6])<<48 | uint64(seed[7])<<56) % n
		c := (uint64(seed[8]) | uint64(seed[9])<<8 | uint64(seed[10])<<16 | uint64(seed[11])<<24 |
			uint64(seed[12])<<32 | uint64(seed[13])<<40 | uint64(seed[14])<<48 | uint64(seed[15])<<56) % n
		if c == 0 {
			c = 1
		}
		if g := brent(n, y, c); g != 1 && g != n {
			p, q = order(g, n/g)
			return p, q, true
		}
	}
	return 0, 0, false
}

func order(a, b uint64) (uint64, uint64) {
	if a > b {
		return b, a
	}
	return a, b
}

func mulMod(a, b, m uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, rem := bits.Div64(hi%m, lo, m)
	return rem
}

func gcd64(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// brent runs one Pollard-Brent rho walk x -> x^2+c (mod n), batching the gcd
// over up to 128 steps.
func brent(n, y, c uint64) uint64 {
	const batch = 128
	f := func(x uint64) uint64 {
		r, carry := bits.Add64(mulMod(x, x, n), c, 0)
		if carry != 0 || r >= n {
			r -= n
		}
		return r
	}
	var x, ys uint64
	g, q := uint64(1), uint64(1)
	for r := uint64(1); g == 1; r <<= 1 {
		x = y
		for i := uint64(0); i < r; i++ {
			y = f(y)
		}
		for k := uint64(0); k < r && g == 1; k += batch {
			ys = y
			for i := uint64(0); i < batch && i < r-k; i++ {
				y = f(y)
				d := x - y
				if x < y {
					d = y - x
				}
				q = mulMod(q, d, n)
			}
			g = gcd64(q, n)
		}
		if r > 1<<40 {
			return 1
		}
	}
	if g == n {
		// The batch overshot: step one at a time from the saved point.
		for {
			ys = f(ys)
			d := x - ys
			if x < ys {
				d = ys - x
			}
			if g = gcd64(d, n); g > 1 {
				break
			}
		}
	}
	return g
}

// decomposePQFast tries the uint64 path; nil results mean "use the slow path".
func decomposePQFast(pq *big.Int, randSource io.Reader) (p, q *big.Int) {
	if pq.Sign() <= 0 || pq.BitLen() > 64 {
		return nil, nil
	}
	a, b, ok := decomposePQ64(pq.Uint64(), randSource)
	if !ok || a <= 1 {
		return nil, nil
	}
	return new(big.Int).SetUint64(a), new(big.Int).SetUint64(b)
}
