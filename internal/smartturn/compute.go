package smartturn

import (
	"math"
	"runtime"
	"sync"
)

// matrix is a table of numbers with its rows one after another.
type matrix struct {
	rows, columns int
	numbers       []float32
}

// newMatrix returns a matrix of zeros.
func newMatrix(rows, columns int) matrix {
	return matrix{rows: rows, columns: columns, numbers: make([]float32, rows*columns)}
}

// row returns one row, which can be changed.
func (m matrix) row(i int) []float32 {
	return m.numbers[i*m.columns : (i+1)*m.columns]
}

// dense is a layer that makes each row into one of another length.
type dense struct {
	// weights has a row for each number that comes out.
	weights matrix
	// bias is what is added to each number that comes out; nil for nothing.
	bias []float32
}

// apply returns the rows that the layer makes of those of in.
func (d dense) apply(in matrix) matrix {
	out := newMatrix(in.rows, d.weights.rows)
	inParallel(in.rows, func(i int) {
		from, to := in.row(i), out.row(i)
		for j := range to {
			to[j] = dot(from, d.weights.row(j))
			if d.bias != nil {
				to[j] += d.bias[j]
			}
		}
	})
	return out
}

// norm is a layer that brings the numbers of each row to a common size.
type norm struct {
	scale, bias []float32
}

// apply returns the rows that the layer makes of those of in.
func (n norm) apply(in matrix) matrix {
	const tiny = 1e-5
	out := newMatrix(in.rows, in.columns)
	inParallel(in.rows, func(i int) {
		from, to := in.row(i), out.row(i)
		var sum, squares float64
		for _, x := range from {
			sum += float64(x)
		}
		mean := sum / float64(len(from))
		for _, x := range from {
			squares += (float64(x) - mean) * (float64(x) - mean)
		}
		size := math.Sqrt(squares/float64(len(from)) + tiny)
		for j, x := range from {
			to[j] = float32((float64(x)-mean)/size)*n.scale[j] + n.bias[j]
		}
	})
	return out
}

// each changes every number of m.
func (m matrix) each(change func(x float64) float64) matrix {
	inParallel(m.rows, func(i int) {
		row := m.row(i)
		for j, x := range row {
			row[j] = float32(change(float64(x)))
		}
	})
	return m
}

// add adds the numbers of other to those of m.
func (m matrix) add(other matrix) matrix {
	for i, x := range other.numbers {
		m.numbers[i] += x
	}
	return m
}

// gelu is the function between the layers of the model.
func gelu(x float64) float64 {
	return x / 2 * (1 + math.Erf(x/math.Sqrt2))
}

// softmax makes numbers into shares: all above 0, and 1 together.
func softmax(numbers []float32) {
	largest := numbers[0]
	for _, x := range numbers {
		largest = max(largest, x)
	}
	var sum float64
	for i, x := range numbers {
		share := math.Exp(float64(x - largest))
		numbers[i] = float32(share)
		sum += share
	}
	for i := range numbers {
		numbers[i] = float32(float64(numbers[i]) / sum)
	}
}

// dot multiplies the numbers of a and b in pairs and adds that up. Nearly all of
// the time goes here, so it takes eight at once: the processor can work on them
// side by side.
func dot(a, b []float32) float32 {
	b = b[:len(a)]
	var s0, s1, s2, s3, s4, s5, s6, s7 float32
	for len(a) >= 8 && len(b) >= 8 {
		s0 += a[0] * b[0]
		s1 += a[1] * b[1]
		s2 += a[2] * b[2]
		s3 += a[3] * b[3]
		s4 += a[4] * b[4]
		s5 += a[5] * b[5]
		s6 += a[6] * b[6]
		s7 += a[7] * b[7]
		a, b = a[8:], b[8:]
	}
	for i := range a {
		s0 += a[i] * b[i]
	}
	return (s0 + s1) + (s2 + s3) + (s4 + s5) + (s6 + s7)
}

// inParallel calls do for each number below count, on all processors.
func inParallel(count int, do func(i int)) {
	workers := min(runtime.GOMAXPROCS(0), count)
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() {
			for i := worker * count / workers; i < (worker+1)*count/workers; i++ {
				do(i)
			}
		})
	}
	group.Wait()
}
