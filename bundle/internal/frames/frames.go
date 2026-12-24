// Package frames is the format of the embedded image: a file compressed with
// zstd in frames that are decompressed one by one, so that any part of it is
// read without decompressing the rest, in memory.
//
// The file is cut into blocks of 4 KiB. Blocks of zeros are left out and equal
// blocks are kept once; what remains is compressed in frames of 256 blocks,
// all with one dictionary, for what the frames have in common.
//
// The format is a header (type header), the index and the dictionary, each a
// zstd frame, and the frames. The index is a list of little-endian uint32:
// for each block of the file 0 for zeros or 1 + its number among the blocks
// kept, and then the compressed length of each frame.
package frames

import (
	"bytes"
	"container/list"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/klauspost/compress/zstd"
)

const (
	// BlockSize is the size of a block in bytes.
	BlockSize = 4 << 10
	// FrameBlocks is how many blocks a frame has; the last may have fewer.
	FrameBlocks = 256
	frameSize   = FrameBlocks * BlockSize

	// cachedFrames is how many decompressed frames a Reader keeps: 64 MiB.
	// A machine has a cache of its own for what it has read, but reads
	// files in pieces much smaller than a frame.
	cachedFrames = 64

	// maxIndex and maxDictionary bound what a header makes a Reader
	// allocate.
	maxIndex      = 64 << 20
	maxDictionary = 64 << 20
)

// magic begins the format; its digit is the format's version.
var magic = [8]byte{'w', 'i', 'n', 'e', 'i', 'm', 'g', '1'}

type header struct {
	Magic [8]byte
	// Size is the size of the file in bytes, Frames how many frames it has.
	Size   uint64
	Frames uint32
	// Index and Dictionary are the compressed lengths of both.
	Index, Dictionary uint32
}

// Reader reads the file. It may be used by several goroutines at once.
type Reader struct {
	size    int64
	blocks  []uint32
	frames  [][]byte
	decoder *zstd.Decoder

	mu sync.Mutex
	// cache has the frames used last, of type *frame, the latest first, and
	// cached the place of each in it by its number.
	cache  *list.List
	cached map[int]*list.Element
}

// frame is a frame of the cache. load returns it decompressed, which the first
// call does.
type frame struct {
	number int
	load   func() ([]byte, error)
}

// NewReader returns a Reader of data, which must not change.
func NewReader(data []byte) (*Reader, error) {
	var h header
	r := bytes.NewReader(data)
	if err := binary.Read(r, binary.LittleEndian, &h); err != nil {
		return nil, fmt.Errorf("frames: the header: %w", err)
	}
	if h.Magic != magic {
		return nil, errors.New("frames: not a file of this format")
	}
	rest := data[len(data)-r.Len():]
	if uint64(len(rest)) < uint64(h.Index)+uint64(h.Dictionary) {
		return nil, fmt.Errorf("frames: the file is cut short: %w", io.ErrUnexpectedEOF)
	}
	index, err := decompressed(rest[:h.Index], maxIndex)
	if err != nil {
		return nil, fmt.Errorf("frames: the index: %w", err)
	}
	rest = rest[h.Index:]
	dictionary, err := decompressed(rest[:h.Dictionary], maxDictionary)
	if err != nil {
		return nil, fmt.Errorf("frames: the dictionary: %w", err)
	}
	rest = rest[h.Dictionary:]

	blocks := h.Size / BlockSize
	if h.Size%BlockSize != 0 {
		blocks++
	}
	if uint64(len(index)) != 4*(blocks+uint64(h.Frames)) {
		return nil, fmt.Errorf("frames: an index of %d bytes for %d blocks and %d frames", len(index), blocks, h.Frames)
	}
	entries := make([]uint32, len(index)/4)
	for i := range entries {
		entries[i] = binary.LittleEndian.Uint32(index[4*i:])
	}
	f := &Reader{
		size:   int64(h.Size),
		blocks: entries[:blocks],
		frames: make([][]byte, h.Frames),
		cache:  list.New(),
		cached: map[int]*list.Element{},
	}
	for i, length := range entries[blocks:] {
		if uint64(length) > uint64(len(rest)) {
			return nil, fmt.Errorf("frames: the file is cut short: %w", io.ErrUnexpectedEOF)
		}
		f.frames[i], rest = rest[:length], rest[length:]
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("frames: %d bytes after the last frame", len(rest))
	}
	f.decoder, err = zstd.NewReader(nil, zstd.WithDecoderDicts(dictionary), zstd.WithDecoderMaxMemory(frameSize))
	if err != nil {
		return nil, fmt.Errorf("frames: %w", err)
	}
	return f, nil
}

func decompressed(data []byte, limit uint64) ([]byte, error) {
	decoder, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(limit), zstd.WithDecoderConcurrency(1))
	if err != nil {
		return nil, err
	}
	defer decoder.Close()
	return decoder.DecodeAll(data, nil)
}

// Size is the size of the file in bytes.
func (r *Reader) Size() int64 { return r.size }

// ReadAt implements io.ReaderAt.
func (r *Reader) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("frames: a negative offset")
	}
	n := 0
	for n < len(p) && off < r.size {
		at := int(off % BlockSize)
		want := p[n:min(int64(len(p)), int64(n)+BlockSize-int64(at), int64(n)+r.size-off)]
		if block := r.blocks[off/BlockSize]; block == 0 {
			clear(want)
		} else {
			content, err := r.frame(int((block - 1) / FrameBlocks))
			if err != nil {
				return n, err
			}
			at += int((block-1)%FrameBlocks) * BlockSize
			if len(content) < at+len(want) {
				return n, fmt.Errorf("frames: block %d is not in its frame", block-1)
			}
			copy(want, content[at:])
		}
		n += len(want)
		off += int64(len(want))
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// frame returns a frame decompressed: from the cache, or decompressed once
// for all who ask for it meanwhile, without keeping others waiting.
func (r *Reader) frame(number int) ([]byte, error) {
	if number >= len(r.frames) {
		return nil, fmt.Errorf("frames: no frame %d", number)
	}
	r.mu.Lock()
	element, ok := r.cached[number]
	if ok {
		r.cache.MoveToFront(element)
	} else {
		element = r.cache.PushFront(&frame{number: number, load: sync.OnceValues(func() ([]byte, error) {
			content, err := r.decoder.DecodeAll(r.frames[number], make([]byte, 0, frameSize))
			if err != nil {
				return nil, fmt.Errorf("frames: frame %d: %w", number, err)
			}
			return content, nil
		})})
		r.cached[number] = element
		if r.cache.Len() > cachedFrames {
			delete(r.cached, r.cache.Remove(r.cache.Back()).(*frame).number)
		}
	}
	load := element.Value.(*frame).load
	r.mu.Unlock()
	return load()
}
