package itsmygo

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

//go:embed all:builtin
var builtinFS embed.FS

// Load creates a registry from the embedded tables and an optional project
// override directory. A missing project directory is not an error.
//
/// Agent:::Load load embedded and project itsmygo tables
func Load(projectDir string) (*Registry, error) {
	registry := &Registry{Tables: map[string]*Table{}}
	if err := loadFS(registry, builtinFS, "builtin", "builtin/", 0); err != nil {
		return nil, err
	}
	if projectDir != "" {
		if info, err := os.Stat(projectDir); err == nil && info.IsDir() {
			if err := loadDir(registry, projectDir, projectTableDisplayPrefix(projectDir), 1); err != nil {
				return nil, err
			}
		} else if err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("read itsmygo directory %s: %w", projectDir, err)
		}
	}
	return registry, nil
}

/// Agent:::projectTableDisplayPrefix name project table files for diagnostics
func projectTableDisplayPrefix(projectDir string) string {
	cleaned := filepath.Clean(projectDir)
	if filepath.Base(cleaned) == "itsmygo" && filepath.Base(filepath.Dir(cleaned)) == ".fgo" {
		return ".fgo/itsmygo/"
	}
	return "itsmygo/"
}

/// Agent:::loadFS walk an fs.FS and load all itsmygo tables
func loadFS(registry *Registry, filesystem fs.FS, root, displayPrefix string, priority int) error {
	return fs.WalkDir(filesystem, root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".itsmygo") {
			return nil
		}
		relative, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		data, err := fs.ReadFile(filesystem, filePath)
		if err != nil {
			return err
		}
		return loadTableData(registry, relative, displayPrefix+relative, data, priority)
	})
}

/// Agent:::loadDir walk a project override directory
func loadDir(registry *Registry, root, displayPrefix string, priority int) error {
	return filepath.WalkDir(root, func(filePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			name := entry.Name()
			if filePath != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".itsmygo") {
			return nil
		}
		relative, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		display := displayPrefix + filepath.ToSlash(relative)
		return loadTableData(registry, filepath.ToSlash(relative), display, data, priority)
	})
}

/// Agent:::loadTableData parse and index one table file
func loadTableData(registry *Registry, relative, display string, data []byte, priority int) error {
	if !strings.HasSuffix(relative, ".itsmygo") {
		return nil
	}
	tablePath := strings.TrimSuffix(relative, ".itsmygo")
	global := tablePath == "core"
	rules, err := ParseTable(display, data, priority, global)
	if err != nil {
		return err
	}
	if global {
		registry.Global = append(registry.Global, rules...)
	} else {
		table := registry.Tables[tablePath]
		if table == nil {
			table = &Table{ImportPath: tablePath}
			registry.Tables[tablePath] = table
		}
		table.Rules = append(table.Rules, rules...)
	}
	registry.Sources = append(registry.Sources, display)
	return nil
}

/// Agent:::TableFor return the merged table for an import path
func (r *Registry) TableFor(importPath string) *Table {
	importPath = path.Clean(filepath.ToSlash(importPath))
	return r.Tables[importPath]
}

/// Agent:::TablePaths list all table import paths
func (r *Registry) TablePaths() []string {
	paths := make([]string, 0, len(r.Tables))
	for tablePath := range r.Tables {
		paths = append(paths, tablePath)
	}
	return paths
}
