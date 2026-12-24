package frames

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"runtime"
	"sync"
)

// Compressor makes the zstd frames of the format.
type Compressor interface {
	// Dictionary returns a dictionary for frames of the blocks.
	Dictionary(blocks []byte) ([]byte, error)
	// Compress returns a zstd frame of data, made with the dictionary if
	// there is one. It is called by several goroutines at once.
	Compress(data, dictionary []byte) ([]byte, error)
}

// Write writes the file that r reads in the format to w.
func Write(w io.Writer, r io.Reader, compressor Compressor) error {
	size, blocks, kept, err := distinct(r)
	if err != nil {
		return fmt.Errorf("frames: %w", err)
	}
	dictionary, err := compressor.Dictionary(kept)
	if err != nil {
		return fmt.Errorf("frames: the dictionary: %w", err)
	}

	frames := make([][]byte, (len(kept)+frameSize-1)/frameSize)
	errs := make([]error, len(frames))
	running := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i := range frames {
		running <- struct{}{}
		wg.Go(func() {
			defer func() { <-running }()
			frames[i], errs[i] = compressor.Compress(kept[i*frameSize:min((i+1)*frameSize, len(kept))], dictionary)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("frames: %w", err)
	}

	index := make([]byte, 0, 4*(len(blocks)+len(frames)))
	for _, block := range blocks {
		index = binary.LittleEndian.AppendUint32(index, block)
	}
	for _, frame := range frames {
		index = binary.LittleEndian.AppendUint32(index, uint32(len(frame)))
	}
	if index, err = compressor.Compress(index, nil); err != nil {
		return fmt.Errorf("frames: the index: %w", err)
	}
	if dictionary, err = compressor.Compress(dictionary, nil); err != nil {
		return fmt.Errorf("frames: the dictionary: %w", err)
	}
	var out bytes.Buffer
	if err := binary.Write(&out, binary.LittleEndian, header{
		Magic:      magic,
		Size:       uint64(size),
		Frames:     uint32(len(frames)),
		Index:      uint32(len(index)),
		Dictionary: uint32(len(dictionary)),
	}); err != nil {
		return fmt.Errorf("frames: %w", err)
	}
	for _, part := range append([][]byte{out.Bytes(), index, dictionary}, frames...) {
		if _, err := w.Write(part); err != nil {
			return fmt.Errorf("frames: %w", err)
		}
	}
	return nil
}

// distinct cuts a file into blocks, the last filled up with zeros. It returns
// the size of the file, the index's entry of each block, and the blocks to
// keep one after another.
func distinct(r io.Reader) (size int64, blocks []uint32, kept []byte, err error) {
	entries := map[[BlockSize]byte]uint32{{}: 0}
	for {
		var block [BlockSize]byte
		n, err := io.ReadFull(r, block[:])
		if n > 0 {
			size += int64(n)
			entry, ok := entries[block]
			if !ok {
				kept = append(kept, block[:]...)
				entry = uint32(len(kept) / BlockSize)
				entries[block] = entry
			}
			blocks = append(blocks, entry)
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return size, blocks, kept, nil
		}
		if err != nil {
			return 0, nil, nil, err
		}
	}
}
