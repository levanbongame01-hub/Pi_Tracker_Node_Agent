//go:build !windows

package identity

import "os"

func setPrivateDirectoryMode(path string, mode os.FileMode) error {
	return os.Chmod(path, mode)
}

func hasPrivateFilePermissions(info os.FileInfo) bool {
	return info.Mode().Perm()&0077 == 0
}
