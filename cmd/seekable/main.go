// Command seekable compresses a file in zstd's seekable format: independent
// frames, and a table of their sizes at the end, so that any part of the file
// is read by decompressing only the frames that have it. zstd -d decompresses
// all of it as any other zstd file.
//
//	seekable INPUT OUTPUT
//
// The format is described in contrib/seekable_format of zstd. The frames are
// made by the zstd command, whose highest levels are not in Go's packages.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
)

const (
	// frameSize is a trade: larger frames compress better, and cost more
	// to read a little of.
	frameSize = 4 << 20

	skippableMagic = 0x184D2A5E
	seekableMagic  = 0x8F92EAB1
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: seekable INPUT OUTPUT")
		os.Exit(2)
	}
	if err := compress(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "seekable:", err)
		os.Exit(1)
	}
}

func compress(input, output string) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	frames := make([][]byte, (len(data)+frameSize-1)/frameSize)
	errs := make([]error, len(frames))
	running := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i := range frames {
		running <- struct{}{}
		wg.Go(func() {
			defer func() { <-running }()
			frames[i], errs[i] = frame(part(data, i))
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}

	// The table: a skippable frame with the compressed and decompressed
	// size of each frame, and a footer of their number, a descriptor (no
	// checksums: the frames have their own) and the format's magic.
	const footerSize = 9
	table := binary.LittleEndian.AppendUint32(nil, skippableMagic)
	table = binary.LittleEndian.AppendUint32(table, uint32(8*len(frames)+footerSize))
	for i, frame := range frames {
		table = binary.LittleEndian.AppendUint32(table, uint32(len(frame)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(part(data, i))))
	}
	table = binary.LittleEndian.AppendUint32(table, uint32(len(frames)))
	table = append(table, 0)
	table = binary.LittleEndian.AppendUint32(table, seekableMagic)
	return os.WriteFile(output, bytes.Join(append(frames, table), nil), 0o644)
}

// part is the content of a frame.
func part(data []byte, frame int) []byte {
	return data[frame*frameSize : min((frame+1)*frameSize, len(data))]
}

func frame(data []byte) ([]byte, error) {
	cmd := exec.Command("zstd", "-q", "-19", "--check", "-c", fmt.Sprintf("--stream-size=%d", len(data)))
	cmd.Stdin = bytes.NewReader(data)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", cmd, err, stderr.Bytes())
	}
	return stdout.Bytes(), nil
}
