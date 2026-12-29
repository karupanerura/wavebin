package wavebin

import (
	"fmt"
	"io"
	"math"
)

type PCMWriter[T PCMSample] struct {
	W io.Writer
}

// WriteSamples writes complete frames in batches and returns the number of bytes written.
func (w *PCMWriter[T]) WriteSamples(samples ...T) (n int64, err error) {
	// Bound scratch space for long recordings while allowing a full WAVE block
	// (nBlockAlign is a 16-bit byte count) to fit without splitting a frame.
	const batchSize = 64 << 10
	var buf []byte
	flush := func() error {
		written, err := w.W.Write(buf)
		n += int64(written)
		if err == nil && written != len(buf) {
			return io.ErrShortWrite
		}
		buf = buf[:0]
		return err
	}

	for _, sample := range samples {
		size := sample.ByteSize()
		if size <= 0 || size > math.MaxUint16 {
			return n, fmt.Errorf("wavebin: invalid PCM frame size %d", size)
		}
		if len(buf)+size > batchSize {
			if err := flush(); err != nil {
				return n, err
			}
		}
		start, end := len(buf), len(buf)+size
		if end > cap(buf) {
			// A fixed-width batch needs just one allocation. Allow custom
			// samples to vary in size without assuming the first is widest.
			capacity := batchSize
			if buf == nil && len(samples) <= batchSize/size {
				capacity = len(samples) * size
			}
			next := make([]byte, capacity)
			copy(next, buf)
			buf = next
		}
		buf = buf[:end]
		sample.PutSamples(buf[start:end:end])
	}
	if len(buf) > 0 {
		err = flush()
	}
	return n, err
}
