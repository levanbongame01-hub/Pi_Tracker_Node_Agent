//go:build !windows

package securestore

import "os"

// syncDirectory flushes directory-entry changes on platforms that support
// syncing an opened directory. The encrypted record itself is synced before
// rename; this additionally requests persistence of the rename on Unix.
func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
