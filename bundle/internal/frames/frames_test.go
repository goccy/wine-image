package frames_test

import (
	"bytes"
	"errors"
	"io"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/goccy/go-wine-bundle/internal/frames"
)

const frameSize = frames.FrameBlocks * frames.BlockSize

// compressor compresses with the zstd package. Its dictionary has nothing of
// the file in it: that the frames need it is what matters here.
type compressor struct{}

func (compressor) Dictionary([]byte) ([]byte, error) {
	var samples [][]byte
	random := rand.New(rand.NewPCG(1, 2))
	for range 100 {
		sample := make([]byte, 1000)
		for i := range sample {
			sample[i] = byte(random.IntN(8))
		}
		samples = append(samples, sample)
	}
	return zstd.BuildDict(zstd.BuildDictOptions{ID: 1, Contents: samples, History: samples[0], Offsets: [3]int{1, 4, 8}})
}

func (compressor) Compress(data, dictionary []byte) ([]byte, error) {
	var options []zstd.EOption
	if dictionary != nil {
		options = append(options, zstd.WithEncoderDict(dictionary))
	}
	encoder, err := zstd.NewWriter(nil, options...)
	if err != nil {
		return nil, err
	}
	return encoder.EncodeAll(data, nil), encoder.Close()
}

// file is a file with zeros, equal blocks and random ones, of more frames than
// a Reader keeps, that does not end at the end of a block.
func file() []byte {
	random := rand.New(rand.NewPCG(3, 4))
	data := make([]byte, 80*frameSize+1234)
	for at := 0; at < len(data); at += frames.BlockSize {
		block := data[at:min(at+frames.BlockSize, len(data))]
		switch random.IntN(8) {
		case 0:
		case 1:
			copy(block, data[:frames.BlockSize])
		default:
			for i := range block {
				block[i] = byte(random.IntN(16))
			}
		}
	}
	return data
}

func written(t *testing.T, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := frames.Write(&out, bytes.NewReader(data), compressor{}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestReaderReadsWhatWasWritten(t *testing.T) {
	data := file()
	for _, size := range []int{0, 1, frames.BlockSize, frameSize, len(data)} {
		r, err := frames.NewReader(written(t, data[:size]))
		if err != nil {
			t.Fatalf("%d bytes: %v", size, err)
		}
		got, err := io.ReadAll(io.NewSectionReader(r, 0, r.Size()+1))
		if err != nil || !bytes.Equal(got, data[:size]) {
			t.Errorf("%d bytes: read %d others, %v", size, len(got), err)
		}
	}
}

func TestReaderIsReadByManyAtOnce(t *testing.T) {
	data := file()
	r, err := frames.NewReader(written(t, data))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for seed := range uint64(8) {
		wg.Go(func() {
			random := rand.New(rand.NewPCG(seed, 5))
			for range 300 {
				off := random.IntN(len(data) + 10)
				p := make([]byte, random.IntN(3*frames.BlockSize))
				var want []byte
				if off < len(data) {
					want = data[off:min(off+len(p), len(data))]
				}
				n, err := r.ReadAt(p, int64(off))
				if !bytes.Equal(p[:n], want) || (n < len(p)) != errors.Is(err, io.EOF) || (n == len(p) && err != nil) {
					t.Errorf("%d bytes at %d: read %d, want %d, %v", len(p), off, n, len(want), err)
				}
			}
		})
	}
	wg.Wait()
}

func TestReaderRefusesADamagedFile(t *testing.T) {
	good := written(t, file()[:3*frameSize])
	other := bytes.Clone(good)
	other[0]++
	for name, data := range map[string][]byte{
		"empty":         nil,
		"other format":  other,
		"cut short":     good[:len(good)-1],
		"only a header": good[:28],
		"followed":      append(bytes.Clone(good), 0),
	} {
		if _, err := frames.NewReader(data); err == nil {
			t.Errorf("%s: no error", name)
		}
	}

	// A frame is read, and found damaged, when it is needed.
	damaged := bytes.Clone(good)
	damaged[len(damaged)-frameSize/4] ^= 0xFF
	r, err := frames.NewReader(damaged)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, io.NewSectionReader(r, 0, r.Size())); err == nil {
		t.Error("a damaged frame was read")
	}
}
