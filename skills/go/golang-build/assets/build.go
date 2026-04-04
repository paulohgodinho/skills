package main

import (
	"fmt"
	"os"
	"os/exec"
)

const (
	BinaryName   = "myapp"
	C_GO_ENABLED = 0
)

var (
	platforms = []struct {
		OS   string
		Arch string
	}{
		{"linux", "amd64"},
		{"windows", "amd64"},
		{"darwin", "arm64"},
	}

	buildOptions = []string{
		"-o", BinaryName,
		// Add more options here as needed:
		// "-v",           // verbose
		// "-trimpath",    // remove leading directory components
		// "-ldflags", "-s -w", // strip symbols and debug info
	}
)

func main() {
	for _, platform := range platforms {
		fmt.Printf("Building for %s/%s...\n", platform.OS, platform.Arch)

		cmd := exec.Command("go", append([]string{"build"}, buildOptions...)...)
		cmd.Env = append(os.Environ(),
			fmt.Sprintf("GOOS=%s", platform.OS),
			fmt.Sprintf("GOARCH=%s", platform.Arch),
			fmt.Sprintf("CGO_ENABLED=%d", C_GO_ENABLED),
		)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Build failed for %s/%s: %v\n", platform.OS, platform.Arch, err)
			os.Exit(1)
		}
	}
	fmt.Println("Build completed successfully!")
}
