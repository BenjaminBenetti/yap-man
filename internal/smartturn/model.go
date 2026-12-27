// Package smartturn tells whether someone is done talking or only pausing, from
// how they sound. It runs Smart Turn v3, a small model by Pipecat, on the
// processor: https://github.com/pipecat-ai/smart-turn.
//
//	8 s of sound ─► spectrum ─► 2 convolutions ─► 4 blocks of attention
//	                            ─► one weighted average over time ─► done?
//
// The layers and their names are those of the file that transcribe.cpp uses:
// https://huggingface.co/handy-computer/smart-turn-v3.2-gguf.
package smartturn

import (
	"fmt"
	"math"

	"github.com/BenjaminBenetti/yap-man/internal/gguf"
)

// The sizes of the model.
const (
	width     = 384
	positions = columns / 2
	heads     = 6
	headWidth = width / heads
	blocks    = 4
	innerSize = 4 * width
	poolSize  = 256
	lastSize  = 64
	reach     = 3 // how many columns a convolution looks at
)

// done is the probability from which on the speaker is taken to be done.
const done = 0.5

// Model is Smart Turn. It is safe for concurrent use.
type Model struct {
	filters   matrix
	shape     []float32
	hear      [2]dense
	places    matrix
	blocks    [blocks]block
	last      norm
	attention [2]dense
	squeeze   dense
	squeezed  norm
	judge     [2]dense
}

// block is a part of the model in which each moment looks at all others.
type block struct {
	before                norm
	query, key, value, to dense
	between               norm
	widen, narrow         dense
}

// Load reads the model from a GGUF file.
func Load(path string) (*Model, error) {
	tensors, err := gguf.Read(path)
	if err != nil {
		return nil, err
	}
	model, err := newModel(tensors)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return model, nil
}

// newModel puts the tensors in their places.
func newModel(tensors gguf.Tensors) (*Model, error) {
	from := &parts{tensors: tensors}
	model := &Model{
		filters: from.matrix("frontend.mel_filterbank", bands, tones),
		shape:   from.numbers("frontend.window", frame),
		hear: [2]dense{
			from.dense("enc.conv.0", width, bands*reach),
			from.dense("enc.conv.1", width, width*reach),
		},
		places:    from.matrix("enc.pos_emb.weight", positions, width),
		last:      from.norm("enc.final_norm", width),
		attention: [2]dense{from.dense("head.pool.0", poolSize, width), from.dense("head.pool.2", 1, poolSize)},
		squeeze:   from.dense("head.cls.0", poolSize, width),
		squeezed:  from.norm("head.cls.1", poolSize),
		judge:     [2]dense{from.dense("head.cls.4", lastSize, poolSize), from.dense("head.cls.6", 1, lastSize)},
	}
	for i := range model.blocks {
		name := fmt.Sprintf("enc.blocks.%d.", i)
		model.blocks[i] = block{
			before:  from.norm(name+"norm_attn", width),
			query:   from.dense(name+"attn.q", width, width),
			key:     dense{weights: from.matrix(name+"attn.k.weight", width, width)},
			value:   from.dense(name+"attn.v", width, width),
			to:      from.dense(name+"attn.out", width, width),
			between: from.norm(name+"norm_ffn", width),
			widen:   from.dense(name+"ffn.fc1", innerSize, width),
			narrow:  from.dense(name+"ffn.fc2", width, innerSize),
		}
	}
	return model, from.err
}

// Ended reports whether the speaker in pcm is done talking.
func (m *Model) Ended(pcm []byte) bool {
	return m.probability(pcm) >= done
}

// probability returns how likely it is that the speaker in pcm is done, from 0 to 1.
func (m *Model) probability(pcm []byte) float64 {
	heard := spectrum(window(pcm), m.filters, m.shape)
	moments := convolve(m.hear[0], heard, 1)
	moments = convolve(m.hear[1], turned(moments), 2).add(m.places)
	for i := range m.blocks {
		moments = m.blocks[i].apply(moments)
	}
	moments = m.last.apply(moments)
	return m.decide(moments)
}

// decide makes one probability of all moments, some of which count for more.
func (m *Model) decide(moments matrix) float64 {
	shares := m.attention[1].apply(m.attention[0].apply(moments).each(math.Tanh)).numbers
	softmax(shares)
	summary := newMatrix(1, width)
	for i, share := range shares {
		for j, x := range moments.row(i) {
			summary.numbers[j] += share * x
		}
	}
	summary = m.squeezed.apply(m.squeeze.apply(summary)).each(gelu)
	verdict := m.judge[1].apply(m.judge[0].apply(summary).each(gelu)).numbers[0]
	return 1 / (1 + math.Exp(-float64(verdict)))
}

// apply passes the moments through the block.
func (b *block) apply(moments matrix) matrix {
	moments = b.attend(b.before.apply(moments)).add(moments)
	inner := b.widen.apply(b.between.apply(moments)).each(gelu)
	return b.narrow.apply(inner).add(moments)
}

// attend makes each moment into a mix of all moments, by how much the query of
// the one goes with the keys of the others. Each head does so for its own part
// of the numbers.
func (b *block) attend(in matrix) matrix {
	queries, keys, values := b.query.apply(in), b.key.apply(in), turned(b.value.apply(in))
	mixed := newMatrix(in.rows, width)
	inParallel(in.rows, func(i int) {
		shares := make([]float32, in.rows)
		for head := range heads {
			from, to := head*headWidth, (head+1)*headWidth
			query := queries.row(i)[from:to]
			for j := range shares {
				shares[j] = dot(query, keys.row(j)[from:to]) / 8 // the root of headWidth
			}
			softmax(shares)
			for j := from; j < to; j++ {
				mixed.row(i)[j] = dot(shares, values.row(j))
			}
		}
	})
	return b.to.apply(mixed)
}

// convolve passes a layer along the columns of in, a few at a time, and returns
// a row for each place that it stops at. Outside of in there are zeros.
func convolve(layer dense, in matrix, step int) matrix {
	seen := newMatrix(in.columns/step, in.rows*reach)
	for i := range seen.rows {
		row := seen.row(i)
		for j := range reach {
			column := i*step + j - reach/2
			if column < 0 || column >= in.columns {
				continue
			}
			for k := range in.rows {
				row[k*reach+j] = in.numbers[k*in.columns+column]
			}
		}
	}
	return layer.apply(seen).each(gelu)
}

// turned returns m with its rows as columns.
func turned(m matrix) matrix {
	out := newMatrix(m.columns, m.rows)
	for i := range m.rows {
		for j, x := range m.row(i) {
			out.numbers[j*m.rows+i] = x
		}
	}
	return out
}

// parts takes the layers out of a file. After an error it returns nothing of
// use, and err says what it was.
type parts struct {
	tensors gguf.Tensors
	err     error
}

// numbers returns a tensor that should have count numbers.
func (p *parts) numbers(name string, count int) []float32 {
	numbers := p.tensors[name]
	if len(numbers) != count && p.err == nil {
		p.err = fmt.Errorf("%s has %d numbers instead of %d", name, len(numbers), count)
	}
	return numbers
}

// matrix returns a tensor as a matrix.
func (p *parts) matrix(name string, rows, columns int) matrix {
	return matrix{rows: rows, columns: columns, numbers: p.numbers(name, rows*columns)}
}

// dense returns a layer that makes in numbers into out numbers.
func (p *parts) dense(name string, out, in int) dense {
	return dense{weights: p.matrix(name+".weight", out, in), bias: p.numbers(name+".bias", out)}
}

// norm returns a layer for rows of the given length.
func (p *parts) norm(name string, length int) norm {
	return norm{scale: p.numbers(name+".weight", length), bias: p.numbers(name+".bias", length)}
}
