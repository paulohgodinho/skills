//go:build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	binaryName = "skills"
	cgoEnabled = "0"
)

var platforms = []struct {
	OS   string
	Arch string
}{
	{"linux", "amd64"},
	{"windows", "amd64"},
	{"darwin", "arm64"},
}

func main() {
	// Output directory is ../bin/ relative to this build script (installer/).
	_, scriptPath, _, _ := runtime.Caller(0)
	outDir := filepath.Join(filepath.Dir(scriptPath), "..", "bin")

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create output dir: %v\n", err)
		os.Exit(1)
	}

	for _, p := range platforms {
		outName := fmt.Sprintf("%s-%s-%s", binaryName, p.OS, p.Arch)
		if p.OS == "windows" {
			outName += ".exe"
		}
		outPath := filepath.Join(outDir, outName)

		fmt.Printf("Building %s/%s -> %s\n", p.OS, p.Arch, outPath)

		cmd := exec.Command("go", "build",
			"-trimpath",
			"-ldflags", "-s -w",
			"-o", outPath,
			"./cmd/skills",
		)
		cmd.Env = append(os.Environ(),
			"GOOS="+p.OS,
			"GOARCH="+p.Arch,
			"CGO_ENABLED="+cgoEnabled,
		)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "build failed for %s/%s: %v\n", p.OS, p.Arch, err)
			os.Exit(1)
		}
	}

	fmt.Println("Build completed successfully!")
}
