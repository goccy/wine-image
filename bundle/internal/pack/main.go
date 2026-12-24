// Command pack makes the file the package embeds from an image docker save
// wrote. It runs the zstd command, whose highest levels and dictionaries make
// a smaller file than the zstd packages of Go do.
//
//	pack IMAGE.tar OUTPUT DIRECTORY
//
// DIRECTORY is for the files it makes on the way, and may be deleted after.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/goccy/go-linux/oci"

	"github.com/goccy/go-wine-bundle/internal/frames"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: pack IMAGE.tar OUTPUT DIRECTORY")
		os.Exit(2)
	}
	if err := pack(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func pack(archive, output, directory string) (err error) {
	image, err := oci.Load(archive, oci.Options{CacheDir: filepath.Join(directory, "images")})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, image.Close()) }()
	out, err := os.Create(output)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()

	r, w := io.Pipe()
	go func() {
		_, err := image.WriteTo(w)
		w.CloseWithError(err)
	}()
	return frames.Write(out, r, command{directory})
}

// command compresses with the zstd command.
type command struct{ directory string }

func (c command) dictionaryFile() string { return filepath.Join(c.directory, "dictionary") }

func (c command) Dictionary(blocks []byte) ([]byte, error) {
	// With its parameters given, zstd makes a dictionary of the size asked
	// for; the ones it finds by itself gave one of a tenth of that.
	const parameters, samples, size = "k=2048,d=8,f=22,accel=2", "256KiB", "2MiB"
	input := filepath.Join(c.directory, "blocks")
	if err := os.WriteFile(input, blocks, 0o600); err != nil {
		return nil, err
	}
	if _, err := zstd(nil, "--train-fastcover="+parameters, "-B"+samples, "--maxdict="+size,
		"-o", c.dictionaryFile(), input); err != nil {
		return nil, err
	}
	return os.ReadFile(c.dictionaryFile())
}

func (c command) Compress(data, dictionary []byte) ([]byte, error) {
	args := []string{"-19", "-c", fmt.Sprintf("--stream-size=%d", len(data))}
	if dictionary != nil {
		args = append(args, "-D", c.dictionaryFile())
	}
	return zstd(data, args...)
}

func zstd(input []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("zstd", append([]string{"-q", "-f"}, args...)...)
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", cmd, err, stderr.Bytes())
	}
	return stdout.Bytes(), nil
}
