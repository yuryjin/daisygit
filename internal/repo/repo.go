package repo

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrNotGitRepo = errors.New("not a git repository")

// Root walks up from cwd until it finds a .git directory.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNotGitRepo
		}
		dir = parent
	}
}

func HooksDir(root string) string {
	return filepath.Join(root, ".git", "hooks")
}

func ConfigDir(root string) string {
	return filepath.Join(root, ".daisygit")
}
