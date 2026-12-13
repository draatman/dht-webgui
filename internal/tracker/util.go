package tracker

import (
	"io"
	"os"
)

// readFileLimited reads at most maxBytes from a file.
func readFileLimited(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return io.ReadAll(io.LimitReader(f, maxBytes))
}
