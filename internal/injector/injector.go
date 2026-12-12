package injector

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	ScriptFilename = "t3-subagent-roster.js"
	StateFilename  = "t3-subagent-roster-state.json"
	ScriptMarker   = `data-t3-subagent-roster="1"`
	ScriptTag      = `    <script defer src="/t3-subagent-roster.js" data-t3-subagent-roster="1"></script>`
)

func ClientDirs(t3Home string) ([]string, error) {
	versionsDir := filepath.Join(t3Home, "runtime", "versions")
	entries, err := os.ReadDir(versionsDir)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		clientDir := filepath.Join(versionsDir, e.Name(), "client")
		if info, err := os.Stat(clientDir); err == nil && info.IsDir() {
			dirs = append(dirs, clientDir)
		}
	}
	return dirs, nil
}

func WriteAtomic(dst string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if old, err := os.ReadFile(dst); err == nil && bytes.Equal(data, old) {
		return nil
	}
	f, err := os.CreateTemp(filepath.Dir(dst), ".roster-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(perm); err == nil {
		_, err = f.Write(data)
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(f.Name(), dst)
}

// SyncAll writes JS + state JSON and idempotently injects our single script tag
// into every T3 Code runtime version client/index.html without disturbing other plugins.
func SyncAll(t3Home string, jsContent []byte, stateJSON []byte) (int, error) {
	dirs, err := ClientDirs(t3Home)
	if err != nil {
		return 0, err
	}
	var errs []error
	synced := 0
	for _, dir := range dirs {
		if len(stateJSON) > 0 {
			if err := WriteAtomic(filepath.Join(dir, StateFilename), stateJSON, 0644); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		if len(jsContent) > 0 {
			if err := WriteAtomic(filepath.Join(dir, ScriptFilename), jsContent, 0644); err != nil {
				errs = append(errs, err)
				continue
			}
			if err := ensureIndexTag(filepath.Join(dir, "index.html")); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		synced++
	}
	return synced, errors.Join(errs...)
}
func SyncStateOnly(home string, data []byte) error { _, err := SyncAll(home, nil, data); return err }

func ensureIndexTag(indexPath string) error {
	rawBytes, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	raw := string(rawBytes)
	if strings.Contains(raw, ScriptMarker) {
		return nil
	}
	idx := strings.LastIndex(raw, "</body>")
	if idx < 0 {
		return fmt.Errorf("</body> not found in %s", indexPath)
	}
	updated := raw[:idx] + ScriptTag + "\n" + raw[idx:]
	return WriteAtomic(indexPath, []byte(updated), 0o644)
}

// RemoveAll cleanly strips ONLY our script tag and files from every client dir,
// preserving other plugins (such as t3code-quota-plugin).
func RemoveAll(t3Home string) (int, error) {
	dirs, err := ClientDirs(t3Home)
	if err != nil {
		return 0, err
	}
	cleaned := 0
	var errs []error
	for _, clientDir := range dirs {
		for _, name := range []string{ScriptFilename, StateFilename} {
			if err := os.Remove(filepath.Join(clientDir, name)); err != nil && !os.IsNotExist(err) {
				errs = append(errs, err)
			}
		}
		indexPath := filepath.Join(clientDir, "index.html")
		rawBytes, err := os.ReadFile(indexPath)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		raw := string(rawBytes)
		if strings.Contains(raw, ScriptMarker) {
			next := strings.ReplaceAll(raw, ScriptTag+"\n", "")
			if err := WriteAtomic(indexPath, []byte(next), 0o644); err == nil {
				cleaned++
			} else {
				errs = append(errs, err)
			}
		}
	}
	return cleaned, errors.Join(errs...)
}
