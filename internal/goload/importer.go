package goload

import (
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// exportImporter resolves packages through `go list -deps -export`, which is
// module-aware and populates the build cache on demand.
type exportImporter struct {
	goBinary string
	workDir  string
	imp      types.Importer

	mu      sync.Mutex
	exports map[string]string
}

/// Agent:::New create a module-aware importer backed by go list export data
func New(goBinary, workDir string) (types.Importer, error) {
	if goBinary == "" {
		path, err := exec.LookPath("go")
		if err != nil {
			return nil, fmt.Errorf("find go command: %w", err)
		}
		goBinary = path
	}
	if workDir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		workDir = cwd
	}
	loader := &exportImporter{
		goBinary: goBinary,
		workDir:  workDir,
		exports:  map[string]string{},
	}
	loader.imp = importer.ForCompiler(token.NewFileSet(), "gc", loader.lookup)
	return loader.imp, nil
}

/// Agent:::lookup resolve one import path to its compiled export data
func (l *exportImporter) lookup(path string) (io.ReadCloser, error) {
	file, err := l.exportPath(path)
	if err != nil {
		return nil, err
	}
	return os.Open(file)
}

/// Agent:::exportPath find or build the export data path for a package
func (l *exportImporter) exportPath(path string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if file, ok := l.exports[path]; ok && file != "" {
		return file, nil
	}
	if err := l.load(path); err != nil {
		return "", err
	}
	file := l.exports[path]
	if file == "" {
		return "", fmt.Errorf("no export data for %s", path)
	}
	return file, nil
}

/// Agent:::load run go list and merge export data for a package and its deps
func (l *exportImporter) load(path string) error {
	command := exec.Command(l.goBinary, "list", "-deps", "-export", "-f", "{{.ImportPath}}\t{{.Export}}", path)
	command.Dir = l.workDir
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go list -export %s: %w\n%s", path, err, string(output))
	}
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 2)
		if len(fields) != 2 {
			continue
		}
		l.exports[fields[0]] = fields[1]
	}
	return nil
}
