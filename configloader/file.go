package configloader

import (
	"cmp"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/cockroachdb/errors"
)

// maxFileSize is the limit for file:// values, so that a wrong path,
// for example to a device, can't exhaust the memory.
const maxFileSize = 16 << 20

// FileReader reads a file by its name, and returns all of its content.
// It's used for file:// values, see FilesIn, Factory.WithFileReader and
// Expander.ReadFile, and for config files, see Factory.WithConfigReader.
type FileReader func(name string) ([]byte, error)

// FilesIn returns FileReader that reads only the files in the specified
// folders and their subfolders. A symbolic link to a file outside of them is
// an error. If there are no folders, then no files can be read.
//
// Use it when the values are not fully trusted:
//
//	f.WithFileReader(configloader.FilesIn("/etc/myapp", "/run/secrets"))
func FilesIn(dirs ...string) FileReader {
	return func(name string) ([]byte, error) {
		file, err := openIn(dirs, name)
		if err != nil {
			return nil, err
		}
		return readAndClose(file)
	}
}

// openIn opens a file in one of the folders
func openIn(dirs []string, name string) (*os.File, error) {
	absName, err := filepath.Abs(name)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to resolve file: %s", name)
	}

	denied := errors.Errorf("file is not in the allowed folders: %s", name)
	for _, dir := range dirs {
		if dir == "" {
			// it would be the current folder, and is likely a missing setting
			continue
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return nil, errors.Wrapf(err, "unable to resolve folder: %s", dir)
		}
		rel, err := filepath.Rel(absDir, absName)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		// it's safe with symbolic links, unlike a check of the path
		file, err := os.OpenInRoot(absDir, rel)
		if err == nil {
			return file, nil
		}
		denied = errors.WithStack(err)
	}
	return nil, denied
}

// readFile is the default FileReader
func readFile(name string) ([]byte, error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return readAndClose(file)
}

func readAndClose(file *os.File) ([]byte, error) {
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if len(data) > maxFileSize {
		return nil, errors.Errorf("file is larger than %d bytes: %s", maxFileSize, file.Name())
	}
	return data, nil
}

// writeConfigFile replaces the file, so that after a failure it has either the
// old or the new content. If it's a symbolic link, then its target is replaced.
func writeConfigFile(name string, data []byte) (retErr error) {
	target, err := linkTarget(name)
	if err != nil {
		return errors.Wrapf(err, "unable to open config file %s", name)
	}
	if info, err := os.Stat(target); err == nil && !info.Mode().IsRegular() {
		return errors.Errorf("unable to open config file %s: not a regular file", name)
	}

	// it's created with 0600 mode, as configs often hold secrets
	file, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*.tmp")
	if err != nil {
		return errors.Wrapf(err, "unable to open config file %s", name)
	}
	temp := file.Name()
	defer func() {
		if retErr != nil {
			_ = file.Close()
			_ = os.Remove(temp)
		}
	}()

	if _, err := file.Write(data); err != nil {
		return errors.Wrapf(err, "unable to write config file %s", name)
	}
	if err := file.Sync(); err != nil {
		return errors.Wrapf(err, "unable to write config file %s", name)
	}
	if err := file.Close(); err != nil {
		return errors.Wrapf(err, "unable to close config file %s", name)
	}
	if err := os.Rename(temp, target); err != nil {
		return errors.Wrapf(err, "unable to replace config file %s", name)
	}
	return nil
}

// linkTarget returns the file that is created when name is written:
// the target of a symbolic link, even if it does not exist, or the name.
func linkTarget(name string) (string, error) {
	target, err := filepath.EvalSymlinks(name)
	if !errors.Is(err, fs.ErrNotExist) {
		return target, err
	}

	// the file does not exist, but its folder must
	folder, file := filepath.Split(name)
	if folder, err = filepath.EvalSymlinks(cmp.Or(folder, ".")); err != nil {
		return "", err
	}
	target = filepath.Join(folder, file)

	link, err := os.Readlink(target)
	if err != nil {
		// not a link
		return target, nil
	}
	if !filepath.IsAbs(link) {
		// not filepath.Join, as .. after a linked folder is the parent of its target
		link = folder + string(filepath.Separator) + link
	}
	return linkTarget(link)
}
