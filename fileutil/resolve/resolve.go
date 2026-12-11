package resolve

import (
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/cockroachdb/errors"
)

// dirMode is the mode of created directories: only for the owner
const dirMode = 0o700

// Directory returns the absolute directory name relative to baseDir.
// If the directory does not exist and create is false, a "not found" error
// is returned, otherwise it's created with 0700 mode.
func Directory(dir string, baseDir string, create bool) (resolved string, err error) {
	if dir == "" {
		return dir, nil
	}
	if filepath.IsAbs(dir) {
		resolved = dir
	} else {
		resolved = filepath.Join(baseDir, dir)
	}
	if _, err := os.Stat(resolved); os.IsNotExist(err) {
		if create {
			if err = os.MkdirAll(resolved, dirMode); err != nil {
				return "", errors.Wrapf(err, "failed to create dir: %q", resolved)
			}
		} else {
			return resolved, errors.WithStack(err)
		}
	}
	return resolved, nil
}

// File returns the absolute file name relative to baseDir.
// If the file does not exist, a "not found" error is returned.
func File(file string, baseDir string) (resolved string, err error) {
	if file == "" {
		return file, nil
	}
	if filepath.IsAbs(file) {
		resolved = file
	} else if baseDir != "" {
		resolved = filepath.Join(baseDir, file)
	} else {
		resolved = file
	}
	if _, err := os.Stat(resolved); os.IsNotExist(err) {
		return resolved, errors.WithStack(err)
	}
	return resolved, nil
}

// ExpandPath returns extrapolated path with resolved ~ or env vars.
// It replaces ${var} or $var in the string according to the values
// of the current environment variables. References to undefined
// variables are replaced by the empty string.
// ~user is not supported, and is returned as is.
func ExpandPath(file string) string {
	if file == "" {
		return file
	}

	// First resolve any environment variables in the path.
	file = os.ExpandEnv(file)

	// Then resolve ~.
	rest, ok := strings.CutPrefix(file, "~")
	if !ok || (rest != "" && !os.IsPathSeparator(rest[0])) {
		return file
	}
	home := homeDir()
	if home == "" {
		return file
	}
	return filepath.Join(home, rest)
}

// homeDir returns the home folder, or an empty string
func homeDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	// HOME may be not set, for example in a service
	if u, err := user.Current(); err == nil {
		return u.HomeDir
	}
	return ""
}
