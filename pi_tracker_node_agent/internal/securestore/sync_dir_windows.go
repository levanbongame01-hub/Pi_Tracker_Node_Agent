//go:build windows

package securestore

// Windows does not support File.Sync on an opened directory through Go's
// portable os.File API (it returns ERROR_ACCESS_DENIED). The encrypted file
// is flushed before the atomic rename; Windows manages directory metadata
// persistence. Do not turn a successful write into a startup failure by
// attempting to fsync a directory handle.
func syncDirectory(_ string) error {
	return nil
}
