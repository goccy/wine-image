// Package winebundle has Wine in the program: a Linux image that runs 64-bit
// Windows programs (arm64, and x64 through FEX), for machines of
// github.com/goccy/go-linux.
//
//	file, err := winebundle.Open()
//	...
//	image, err := oci.Read(file)
//	...
//	vm, err := linux.New(linux.Config{Image: image, Limits: linux.Limits{MemoryBytes: 1 << 30}})
//	...
//	err = vm.Entrypoint(`C:\program.exe`).Run(ctx)
//
// The image is compressed. What a machine reads of it is decompressed in
// memory when it is read; no file is written.
package winebundle

import (
	_ "embed"
	"io"

	"github.com/goccy/go-wine-bundle/internal/frames"
)

//go:embed wine.img
var image []byte

// Open returns the image as a file for oci.Read of go-linux. It may be used by
// several machines at once, and keeps up to 64 MiB of it decompressed.
func Open() (io.ReaderAt, error) {
	return frames.NewReader(image)
}
