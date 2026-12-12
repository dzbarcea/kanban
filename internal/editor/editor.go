// Package editor delegates card text editing to the user's own $EDITOR:
// temp files, the card-edit and next-up formats, validation, and running
// the editor as a suspended subprocess.
package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ResolveEditor returns the editor command line to run: cfgEditor if set,
// else $VISUAL, else $EDITOR, else "vi".
func ResolveEditor(cfgEditor string) string {
	if cfgEditor != "" {
		return cfgEditor
	}
	if v := os.Getenv("VISUAL"); v != "" {
		return v
	}
	if v := os.Getenv("EDITOR"); v != "" {
		return v
	}
	return "vi"
}

func isVimLike(editorCmd string) bool {
	fields := strings.Fields(editorCmd)
	if len(fields) == 0 {
		return false
	}
	base := filepath.Base(fields[0])
	return base == "vim" || base == "nvim"
}

// BuildCmd constructs the *exec.Cmd to run the editor on path. When
// insertAtEnd is true and the editor looks like vim/nvim, it passes
// +startinsert! and +$ so the cursor lands at the end in insert mode
// (used only for the next-up editor).
func BuildCmd(editorCmd, path string, insertAtEnd bool) *exec.Cmd {
	fields := strings.Fields(editorCmd)
	if len(fields) == 0 {
		fields = []string{"vi"}
	}
	args := append([]string{}, fields[1:]...)
	if insertAtEnd && isVimLike(editorCmd) {
		args = append(args, "+startinsert!", "+$")
	}
	args = append(args, path)

	cmd := exec.Command(fields[0], args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}

// TempPath returns the temp file path for editing card id, under
// $XDG_RUNTIME_DIR or $TMPDIR.
func TempPath(id string) string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.Getenv("TMPDIR")
	}
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "kb-"+id+".kbedit")
}

// WriteTemp writes content to path, creating/truncating it.
func WriteTemp(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

// ReadTemp reads path's content back.
func ReadTemp(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// RemoveTemp deletes the temp file, ignoring a missing file.
func RemoveTemp(path string) {
	os.Remove(path)
}
