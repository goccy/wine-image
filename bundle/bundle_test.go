package winebundle_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	linux "github.com/goccy/go-linux"
	"github.com/goccy/go-linux/oci"

	winebundle "github.com/goccy/go-wine-bundle"
)

// TestImageRunsWindowsPrograms runs internal/probe, built for each processor,
// with the embedded image on a machine.
func TestImageRunsWindowsPrograms(t *testing.T) {
	file, err := winebundle.Open()
	if err != nil {
		t.Fatal(err)
	}
	image, err := oci.Read(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		arch string
		env  []string
	}{
		{arch: "arm64"},
		// FEX's memory ordering needs a kernel that says whether a fault
		// was a write (the ESR of a signal), which this go-linux's does not.
		{arch: "amd64", env: []string{"FEX_TSOENABLED=0"}},
	} {
		t.Run(test.arch, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
			defer cancel()

			program := filepath.Join(t.TempDir(), "probe.exe")
			build := exec.CommandContext(ctx, "go", "build", "-o", program, "./internal/probe")
			build.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+test.arch, "CGO_ENABLED=0")
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			content, err := os.ReadFile(program)
			if err != nil {
				t.Fatal(err)
			}

			start := time.Now()
			vm, err := linux.New(linux.Config{
				Image:  image,
				CPU:    linux.CPUConfig{JIT: linux.BasicBlockJIT},
				Limits: linux.Limits{MemoryBytes: 1 << 30},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := vm.Close(); err != nil {
					t.Error(err)
				}
			}()
			fs, err := vm.FS(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := fs.WriteFile("wine/drive_c/probe.exe", content, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := fs.Close(); err != nil {
				t.Fatal(err)
			}
			probe := vm.Entrypoint(`C:\probe.exe`)
			probe.Env = test.env
			out, err := probe.CombinedOutput(ctx)
			t.Logf("%v\n%s", time.Since(start), out)
			if err != nil {
				t.Error(err)
			}
		})
	}
}
