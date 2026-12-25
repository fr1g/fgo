package shadow

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fr1g/fgo/internal/fgoflags"
	"github.com/fr1g/fgo/internal/goload"
	"github.com/fr1g/fgo/internal/itsmygo"
	"github.com/fr1g/fgo/internal/transpile"
)

// Options customize project discovery.
type Options struct {
	Root     string
	TableDir string
	GengoDir string
	Verbose  bool
}

// Project describes one FGO source module.
type Project struct {
	Root       string
	Mode       fgoflags.Mode
	Language   fgoflags.Language
	ModulePath string
	Requires   []string
	TableDir   string
	GengoDir   string
	Verbose    bool
	GoBinary   string
	Replaces   []Replace
	Warnings   []string
}

// Replace is one go.mod filesystem replacement.
type Replace struct {
	OldPath    string
	OldVersion string
	NewPath    string
}

// Build describes a completed shadow build.
type Build struct {
	Dir      string
	Files    int
	Wrappers int
	Warnings []string
}

// goModJSON is the subset of `go mod edit -json` used here.
type goModJSON struct {
	Module struct {
		Path string
	}
	Require []struct {
		Path     string
		Version  string
		Indirect bool
	}
	Replace []struct {
		Old struct {
			Path    string
			Version string
		}
		New struct {
			Path    string
			Version string
		}
	}
}

/// Agent:::Discover find and validate an FGO project
func Discover(options Options) (*Project, error) {
	root := options.Root
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		root, err = findRoot(cwd)
		if err != nil {
			return nil, err
		}
	} else {
		absolute, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		root = absolute
	}
	info, err := os.Stat(filepath.Join(root, "go.mod"))
	if err != nil || info.IsDir() {
		return nil, fmt.Errorf("%s has no go.mod; run go mod init or fgo init first", root)
	}

	project := &Project{
		Root:     root,
		TableDir: options.TableDir,
		GengoDir: options.GengoDir,
		Verbose:  options.Verbose,
	}
	if project.TableDir == "" {
		project.TableDir = filepath.Join(root, ".fgo", "itsmygo")
	} else if !filepath.IsAbs(project.TableDir) {
		project.TableDir = filepath.Join(root, project.TableDir)
	}
	if project.GengoDir == "" {
		project.GengoDir = filepath.Join(root, ".gengo")
	} else if !filepath.IsAbs(project.GengoDir) {
		project.GengoDir = filepath.Join(root, project.GengoDir)
	}

	project.GoBinary, err = exec.LookPath("go")
	if err != nil {
		return nil, fmt.Errorf("find go command: %w", err)
	}
	modulePath, requires, replaces, err := readGoMod(project.GoBinary, root)
	if err != nil {
		return nil, err
	}
	project.ModulePath = modulePath
	project.Requires = requires
	project.Replaces = replaces
	if project.ModulePath == "" {
		return nil, fmt.Errorf("%s/go.mod has no module directive", root)
	}
	return project, nil
}

/// Agent:::findRoot walk upward looking for go.mod
func findRoot(start string) (string, error) {
	current := start
	for {
		if info, err := os.Stat(filepath.Join(current, "go.mod")); err == nil && !info.IsDir() {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("no go.mod found from %s; run go mod init or fgo init first", start)
		}
		current = parent
	}
}

/// Agent:::readGoMod read module path and replace directives
func readGoMod(goBinary, root string) (string, []string, []Replace, error) {
	command := exec.Command(goBinary, "mod", "edit", "-json")
	command.Dir = root
	output, err := command.Output()
	if err != nil {
		return "", nil, nil, fmt.Errorf("read %s/go.mod: %w", root, err)
	}
	var parsed goModJSON
	if err := json.Unmarshal(output, &parsed); err != nil {
		return "", nil, nil, fmt.Errorf("parse go mod edit output: %w", err)
	}
	requires := make([]string, 0, len(parsed.Require))
	for _, entry := range parsed.Require {
		if entry.Path != "" {
			requires = append(requires, entry.Path)
		}
	}
	replaces := make([]Replace, 0, len(parsed.Replace))
	for _, entry := range parsed.Replace {
		if entry.New.Version != "" {
			continue
		}
		newPath := entry.New.Path
		if newPath == "" {
			continue
		}
		if !filepath.IsAbs(newPath) {
			newPath = filepath.Join(root, newPath)
		}
		absolute, err := filepath.Abs(newPath)
		if err != nil {
			return "", nil, nil, err
		}
		replaces = append(replaces, Replace{
			OldPath:    entry.Old.Path,
			OldVersion: entry.Old.Version,
			NewPath:    absolute,
		})
	}
	return parsed.Module.Path, requires, replaces, nil
}

/// Agent:::Prepare build a fresh .gengo shadow module
func (p *Project) Prepare(registry *itsmygo.Registry) (build *Build, err error) {
	config, err := fgoflags.LoadConfig(p.Root)
	if err != nil {
		return nil, err
	}
	p.Mode = config.Mode
	p.Language = config.Language
	if err := p.checkReservedNames(); err != nil {
		return nil, err
	}
	parent := filepath.Dir(p.GengoDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, err
	}
	temp, err := os.MkdirTemp(parent, "."+filepath.Base(p.GengoDir)+".tmp-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(temp)
		}
	}()

	warnings := make([]string, 0)
	if err := p.copyTree(temp, &warnings); err != nil { // copy source tree
		return nil, err
	}
	if err := p.writeGoMod(temp); err != nil { // adjust go.mod for the shadow module
		return nil, err
	}
	fileCount, wrapperCount, err := p.transpileAll(temp, registry, &warnings) // generate Go files and wrappers
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(temp, ".fgo_shadow"), []byte("generated by fgo; safe to delete\n"), 0o644); err != nil {
		return nil, err
	}
	if err := p.swap(temp); err != nil {
		return nil, err
	}
	return &Build{Dir: p.GengoDir, Files: fileCount, Wrappers: wrapperCount, Warnings: warnings}, nil
}

/// Agent:::checkReservedNames reject source paths that collide with fgo_std
func (p *Project) checkReservedNames() error {
	entries, err := os.ReadDir(p.Root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), "fgo_std") {
			return fmt.Errorf("%s uses the reserved .gengo directory name fgo_std; rename or remove it", p.Root)
		}
	}
	if filepath.Clean(p.GengoDir) == filepath.Clean(p.Root) {
		return fmt.Errorf("shadow directory must not be the project root")
	}
	return nil
}

/// Agent:::copyTree copy source files into the temporary shadow directory
func (p *Project) copyTree(destination string, warnings *[]string) error {
	return filepath.WalkDir(p.Root, func(sourcePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if sourcePath == p.Root {
			return nil
		}
		relative, err := filepath.Rel(p.Root, sourcePath)
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		if entry.IsDir() {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if pathInside(sourcePath, p.GengoDir) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(sourcePath, "go.mod")); err == nil {
				*warnings = append(*warnings, "skipping nested module "+relative)
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(destination, relative), 0o755)
		}
		base := entry.Name()
		if base == "go.mod" || base == "go.sum" || base == ".fgo_shadow" {
			return nil
		}
		if strings.HasSuffix(base, ".fgo") {
			return nil
		}
		targetPath := filepath.Join(destination, relative)
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(sourcePath)
			if err != nil {
				return err
			}
			if err := os.Symlink(link, targetPath); err == nil {
				return nil
			}
		}
		if !info.Mode().IsRegular() {
			*warnings = append(*warnings, "skipping special file "+relative)
			return nil
		}
		return copyFile(sourcePath, targetPath, info.Mode())
	})
}

/// Agent:::writeGoMod copy go.mod and go.sum and adjust local replaces
func (p *Project) writeGoMod(destination string) error {
	goModSource := filepath.Join(p.Root, "go.mod")
	data, err := os.ReadFile(goModSource)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(destination, "go.mod"), data, 0o644); err != nil {
		return err
	}
	if sum, err := os.ReadFile(filepath.Join(p.Root, "go.sum")); err == nil {
		if err := os.WriteFile(filepath.Join(destination, "go.sum"), sum, 0o644); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	for _, replace := range p.Replaces {
		oldSpec := replace.OldPath
		if replace.OldVersion != "" {
			oldSpec += "@" + replace.OldVersion
		}
		argument := fmt.Sprintf("-replace=%s=%s", oldSpec, replace.NewPath)
		command := exec.Command(p.GoBinary, "mod", "edit", argument)
		command.Dir = destination
		if output, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("rewrite go.mod replace %s: %w\n%s", oldSpec, err, string(output))
		}
	}
	return nil
}

/// Agent:::transpileAll translate all .fgo files and write wrappers
func (p *Project) transpileAll(destination string, registry *itsmygo.Registry, warnings *[]string) (int, int, error) {
	files := make([]string, 0)
	if err := filepath.WalkDir(p.Root, func(sourcePath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if sourcePath == p.Root {
			return nil
		}
		if entry.IsDir() {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if pathInside(sourcePath, p.GengoDir) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(sourcePath, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(entry.Name(), ".fgo") {
			files = append(files, sourcePath)
		}
		return nil
	}); err != nil {
		return 0, 0, err
	}

	loader, err := goload.New(p.GoBinary, p.Root)
	if err != nil {
		return 0, 0, err
	}
	context := transpile.NewContextWithImporter(p.ModulePath, registry, loader)
	context.Mode = p.Mode
	for _, sourcePath := range files {
		source, err := os.ReadFile(sourcePath)
		if err != nil {
			return 0, 0, err
		}
		relative, err := filepath.Rel(p.Root, sourcePath)
		if err != nil {
			return 0, 0, err
		}
		base := generatedFileName(relative)
		finalPath := filepath.Join(p.GengoDir, base)
		tempPath := filepath.Join(destination, base)
		if _, err := os.Stat(tempPath); err == nil {
			return 0, 0, fmt.Errorf("generated file %s would overwrite a copied source file; rename it", relative)
		}
		if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
			return 0, 0, err
		}
		linePath, err := filepath.Rel(filepath.Dir(finalPath), sourcePath)
		if err != nil {
			return 0, 0, err
		}
		result, err := context.Transpile(sourcePath, source, filepath.ToSlash(linePath))
		if err != nil {
			return 0, 0, err
		}
		*warnings = append(*warnings, result.Warnings...)
		if err := os.WriteFile(tempPath, result.Source, 0o644); err != nil {
			return 0, 0, err
		}
	}
	wrappers := context.Wrappers()
	for _, wrapper := range wrappers {
		targetPath := filepath.Join(destination, filepath.FromSlash(wrapper.RelFile))
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return 0, 0, err
		}
		if err := os.WriteFile(targetPath, wrapper.Source, 0o644); err != nil {
			return 0, 0, err
		}
		for _, skipped := range wrapper.Skipped {
			*warnings = append(*warnings, wrapper.ImportPath+" skipped "+skipped)
		}
	}
	return len(files), len(wrappers), nil
}

/// Agent:::generatedFileName choose a Go file name, preserving test semantics
func generatedFileName(relative string) string {
	base := strings.TrimSuffix(filepath.ToSlash(relative), ".fgo")
	if strings.HasSuffix(base, "_test") {
		return strings.TrimSuffix(base, "_test") + "_fgo_test.go"
	}
	return base + "_fgo.go"
}

/// Agent:::swap replace the old shadow directory with the new one
func (p *Project) swap(temp string) error {
	if info, err := os.Stat(p.GengoDir); err == nil && info.IsDir() {
		if _, err := os.Stat(filepath.Join(p.GengoDir, ".fgo_shadow")); err != nil {
			return fmt.Errorf("%s exists but is not an fgo shadow directory; remove it manually", p.GengoDir)
		}
		if err := os.RemoveAll(p.GengoDir); err != nil {
			return err
		}
	}
	return os.Rename(temp, p.GengoDir)
}

/// Agent:::Clean remove a generated shadow directory
func Clean(gengoDir string) error {
	if _, err := os.Stat(filepath.Join(gengoDir, ".fgo_shadow")); err != nil {
		return fmt.Errorf("%s is not an fgo shadow directory", gengoDir)
	}
	return os.RemoveAll(gengoDir)
}

/// Agent:::copyFile copy one regular file
func copyFile(source, destination string, mode os.FileMode) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(destination, data, mode.Perm())
}

/// Agent:::pathInside report whether child is inside parent
func pathInside(child, parent string) bool {
	child = filepath.Clean(child)
	parent = filepath.Clean(parent)
	if child == parent {
		return true
	}
	return strings.HasPrefix(child, parent+string(filepath.Separator))
}
