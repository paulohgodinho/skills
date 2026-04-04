package install

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/paulohgodinho/skills/installer/src/skill"
)

// Config holds the parameters for an install run.
type Config struct {
	Skills      []skill.Skill
	Destination string // absolute path to the target skills/ directory
	Output      io.Writer
}

// Result holds the outcome of an install run.
type Result struct {
	SkillsWritten []string
	Errors        []error
}

// Err returns a combined error if any writes failed, or nil on full success.
func (r Result) Err() error {
	if len(r.Errors) == 0 {
		return nil
	}
	msgs := make([]error, 0, len(r.Errors))
	for _, e := range r.Errors {
		msgs = append(msgs, e)
	}
	return errors.Join(msgs...)
}

// Run copies the selected skills to the destination directory and streams
// progress to cfg.Output. It always overwrites existing files.
func Run(cfg Config) Result {
	result := Result{
		SkillsWritten: []string{},
		Errors:        []error{},
	}

	fmt.Fprintf(cfg.Output, "Installing %d skill(s) to %s\n\n", len(cfg.Skills), cfg.Destination)

	for _, s := range cfg.Skills {
		var skillErrs []error

		// Always copy SKILL.md.
		if err := copyFile(
			filepath.Join(s.Path, "SKILL.md"),
			filepath.Join(cfg.Destination, s.Name, "SKILL.md"),
		); err != nil {
			skillErrs = append(skillErrs, err)
		}

		// Copy assets/ if present.
		assetsDir := filepath.Join(s.Path, "assets")
		if _, err := os.Stat(assetsDir); err == nil {
			_, errs := copyDir(assetsDir, filepath.Join(cfg.Destination, s.Name, "assets"))
			skillErrs = append(skillErrs, errs...)
		}

		if len(skillErrs) > 0 {
			for _, e := range skillErrs {
				result.Errors = append(result.Errors, e)
			}
			fmt.Fprintf(cfg.Output, "  ✗ %s — %v\n", s.Name, skillErrs[0])
		} else {
			result.SkillsWritten = append(result.SkillsWritten, s.Name)
			fmt.Fprintf(cfg.Output, "  ✓ %s\n", s.Name)
		}
	}

	fmt.Fprintf(cfg.Output, "\n")
	if len(result.Errors) > 0 {
		fmt.Fprintf(cfg.Output, "%d skill(s) installed, %d error(s).\n", len(result.SkillsWritten), len(result.Errors))
	} else {
		fmt.Fprintf(cfg.Output, "Done. %d skill(s) installed to %s\n", len(result.SkillsWritten), cfg.Destination)
	}

	return result
}

// copyFile copies src to dst, creating all intermediate directories.
// Always overwrites the destination if it already exists.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", dst, err)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("opening %s: %w", src, err)
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("creating %s: %w", dst, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("writing %s: %w", dst, err)
	}
	return nil
}

// copyDir recursively copies all files from srcDir to dstDir.
func copyDir(srcDir, dstDir string) (written int, errs []error) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		errs = append(errs, fmt.Errorf("reading %s: %w", srcDir, err))
		return written, errs
	}
	for _, entry := range entries {
		srcPath := filepath.Join(srcDir, entry.Name())
		dstPath := filepath.Join(dstDir, entry.Name())
		if entry.IsDir() {
			w, e := copyDir(srcPath, dstPath)
			written += w
			errs = append(errs, e...)
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				errs = append(errs, err)
			} else {
				written++
			}
		}
	}
	return written, errs
}
