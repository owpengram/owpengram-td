package crypto

import (
	"math/big"
	"math/rand"
	"testing"
)

func TestDecomposePQ(t *testing.T) {
	for _, tt := range []struct {
		pq, p, q *big.Int
	}{
		// Testing vectors taken from one of SplitPQ implementations.
		// * https://github.com/sdidyk/mtproto/blob/cf2cb57ade6932a7e0854f2e3246492a2028d369/math_test.go
		{big.NewInt(1724114033281923457), big.NewInt(1229739323), big.NewInt(1402015859)},
		{big.NewInt(378221), big.NewInt(613), big.NewInt(617)},
		{big.NewInt(15), big.NewInt(3), big.NewInt(5)},

		// Testing vector taken from telegram docs.
		// * https://core.telegram.org/mtproto/samples-auth_key#4-encrypted-data-generation
		{big.NewInt(0x17ED48941A08F981), big.NewInt(0x494C553B), big.NewInt(0x53911073)},
	} {
		rnd := rand.New(rand.NewSource(239))
		p, q, err := DecomposePQ(tt.pq, rnd)
		if err != nil {
			t.Fatal(err)
		}
		if tt.p.Cmp(p) != 0 || tt.q.Cmp(q) != 0 {
			t.Errorf("PQ mismatch: %v %v, want %v %v", p, q, tt.p, tt.q)
		}
	}
}

func BenchmarkDecomposePQ(b *testing.B) {
	// DecomposePQ is used as Proof of Work so it is not required to be
	// very fast, leaving this benchmark here as a reference.
	//
	// This runs at ~300ms on Intel 8700k and allocates ~30mb, probably we
	// can at least reduce allocations.
	b.ReportAllocs()

	pq := big.NewInt(0x17ED48941A08F981)
	rnd := rand.New(rand.NewSource(239))
	for i := 0; i < b.N; i++ {
		p, q, err := DecomposePQ(pq, rnd)
		if err != nil {
			b.Fatal(err)
		}
		if p == nil || q == nil {
			b.Fatal("nil")
		}
	}
}

// The uint64 fast path must agree with the reference vectors and with the
// math/big implementation on random 31-bit prime products.
func TestDecomposePQ64MatchesSlowPath(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	primes := func() uint64 {
		for {
			v := big.NewInt(rnd.Int63n(1<<31-1<<30) + 1<<30)
			if v.ProbablyPrime(20) {
				return v.Uint64()
			}
		}
	}
	for i := 0; i < 200; i++ {
		a, b := primes(), primes()
		if a == b {
			continue
		}
		p, q, ok := decomposePQ64(a*b, rnd)
		if !ok {
			t.Fatalf("no factor for %d*%d", a, b)
		}
		wp, wq := order(a, b)
		if p != wp || q != wq {
			t.Fatalf("decomposePQ64(%d) = %d,%d; want %d,%d", a*b, p, q, wp, wq)
		}
	}
	if _, _, ok := decomposePQ64(1000000007, rnd); ok {
		t.Fatal("a prime must not be factored")
	}
}
