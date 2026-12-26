//go:build windows

package securestore

import (
	"os"
)

// Windows ACLs, rather than Unix permission bits, govern access on NTFS.
// This native-Windows build currently relies on the inherited ACL of the
// parent directory; it does not claim to harden or audit those ACLs. The
// supported deployment keeps Agent data inside its Linux Docker volumes.
func setPrivateDirectoryMode(_ string, _ os.FileMode) error { return nil }

func setPrivateFileMode(_ *os.File, _ os.FileMode) error { return nil }

func hasPrivateFilePermissions(_ os.FileInfo) bool { return true }
