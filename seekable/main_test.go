package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The table at the end says where each frame is, and each decompresses by
// itself to its part of the file.
func TestTableFindsEachFrame(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	data := make([]byte, 2*frameSize+12345)
	for i := range data {
		data[i] = byte(random.IntN(4))
	}
	directory := t.TempDir()
	input, output := filepath.Join(directory, "input"), filepath.Join(directory, "output")
	if err := os.WriteFile(input, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := compress(input, output); err != nil {
		t.Fatal(err)
	}
	file, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	footer := file[len(file)-9:]
	if magic := binary.LittleEndian.Uint32(footer[5:]); magic != seekableMagic {
		t.Fatalf("the file ends with %#x", magic)
	}
	if n := binary.LittleEndian.Uint32(footer); n != 3 {
		t.Fatalf("the table has %d frames, want 3", n)
	}
	table := file[len(file)-9-3*8:]
	var compressed, decompressed uint32
	for i := range 3 {
		size := binary.LittleEndian.Uint32(table[8*i:])
		contentSize := binary.LittleEndian.Uint32(table[8*i+4:])
		cmd := exec.Command("zstd", "-q", "-d", "-c")
		cmd.Stdin = bytes.NewReader(file[compressed : compressed+size])
		got, err := cmd.Output()
		if err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		if want := data[decompressed : decompressed+contentSize]; !bytes.Equal(got, want) {
			t.Errorf("frame %d is not its part of the file", i)
		}
		compressed += size
		decompressed += contentSize
	}
	if int(decompressed) != len(data) || int(compressed)+8+3*8+9 != len(file) {
		t.Errorf("the table has %d bytes of %d, in %d of %d", decompressed, len(data), compressed, len(file))
	}
}
