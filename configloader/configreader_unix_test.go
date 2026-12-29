//go:build unix && !aix && !solaris

// syscall.Mkfifo is not defined on aix, solaris and illumos

package configloader_test

import (
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/configloader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// readRegular opens a file once, without a wait for the writer of a pipe,
// and reads it only if it's a regular file.
func readRegular(name string) ([]byte, error) {
	file, err := os.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return nil, errors.WithStack(err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	return io.ReadAll(file)
}

func TestFactory_WithConfigReader_Pipe(t *testing.T) {
	const maxWait = 10 * time.Second

	for _, name := range []string{"config.yaml", "config.json", "config.toml"} {
		t.Run(name, func(t *testing.T) {
			// a pipe without a writer: open by its name waits
			file := filepath.Join(t.TempDir(), name)
			require.NoError(t, syscall.Mkfifo(file, 0o600))

			f, err := configloader.NewFactory(nil, nil, "")
			require.NoError(t, err)
			f.WithConfigReader(readRegular)

			done := make(chan error, 1)
			go func() {
				var c formatConfig
				_, err := f.Load(file, &c)
				done <- err
			}()
			select {
			case err := <-done:
				assert.EqualError(t, err, "failed to load configuration: unable to read file: not a regular file")
			case <-time.After(maxWait):
				require.Fail(t, "Load waits for the pipe")
			}
		})
	}
}
