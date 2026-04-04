package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Skill represents a single installable skill.
type Skill struct {
	Name     string // e.g. "golang-cli"
	Category string // e.g. "go"
	Path     string // absolute path to the skill folder
}

// Discover walks the skills/ directory relative to the running binary and
// returns all valid skills (directories containing SKILL.md).
//
// Two layouts are supported:
//   - Categorised:  skills/<category>/<skill-name>/SKILL.md  → Category = "<category>"
//   - Standalone:   skills/<skill-name>/SKILL.md             → Category = ""
//
// A top-level directory is treated as a category (not a standalone skill) when
// it contains at least one sub-directory with a SKILL.md file. If a top-level
// directory itself contains SKILL.md it is a standalone skill.
//
// Returned order: categorised skills (sorted by Name) first, then standalone
// skills (sorted by Name) last.
func Discover() ([]Skill, error) {
	skillsRoot, err := resolveSkillsRoot()
	if err != nil {
		return nil, err
	}

	topEntries, err := os.ReadDir(skillsRoot)
	if err != nil {
		return nil, fmt.Errorf("reading skills directory: %w", err)
	}

	var categorised []Skill
	var standalone []Skill

	for _, top := range topEntries {
		if !top.IsDir() {
			continue
		}
		topPath := filepath.Join(skillsRoot, top.Name())

		// Check if this directory is itself a standalone skill.
		if _, err := os.Stat(filepath.Join(topPath, "SKILL.md")); err == nil {
			standalone = append(standalone, Skill{
				Name:     top.Name(),
				Category: "",
				Path:     topPath,
			})
			continue
		}

		// Otherwise treat it as a category and look for skills one level deeper.
		subEntries, err := os.ReadDir(topPath)
		if err != nil {
			return nil, fmt.Errorf("reading category %s: %w", top.Name(), err)
		}
		for _, entry := range subEntries {
			if !entry.IsDir() {
				continue
			}
			skillPath := filepath.Join(topPath, entry.Name())
			if _, err := os.Stat(filepath.Join(skillPath, "SKILL.md")); err != nil {
				continue // no SKILL.md — not a valid skill
			}
			categorised = append(categorised, Skill{
				Name:     entry.Name(),
				Category: top.Name(),
				Path:     skillPath,
			})
		}
	}

	sort.Slice(categorised, func(i, j int) bool {
		return categorised[i].Name < categorised[j].Name
	})
	sort.Slice(standalone, func(i, j int) bool {
		return standalone[i].Name < standalone[j].Name
	})

	return append(categorised, standalone...), nil
}

// resolveSkillsRoot returns the absolute path to the skills/ directory,
// located one level above the directory containing the running binary.
func resolveSkillsRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolving executable path: %w", err)
	}
	// Dereference symlinks so the path is the real binary location.
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("evaluating symlinks: %w", err)
	}
	// Binary is in bin/; skills/ is one level up from bin/.
	skillsRoot := filepath.Join(filepath.Dir(exe), "..", "skills")
	abs, err := filepath.Abs(skillsRoot)
	if err != nil {
		return "", fmt.Errorf("resolving skills root: %w", err)
	}
	return abs, nil
}
