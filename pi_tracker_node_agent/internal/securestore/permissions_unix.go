//go:build !windows

package securestore

import "os"

func setPrivateDirectoryMode(path string, mode os.FileMode) error {
	return os.Chmod(path, mode)
}

func setPrivateFileMode(file *os.File, mode os.FileMode) error {
	return file.Chmod(mode)
}

func hasPrivateFilePermissions(info os.FileInfo) bool {
	return info.Mode().Perm()&0077 == 0
}
