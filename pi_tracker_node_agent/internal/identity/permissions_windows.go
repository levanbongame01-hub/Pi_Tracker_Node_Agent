//go:build windows

package identity

import "os"

// Windows access control is provided by inherited filesystem ACLs. The
// supported deployment stores Agent data inside Linux Docker volumes; this
// native-Windows compatibility build does not audit or harden Windows ACLs.
func setPrivateDirectoryMode(_ string, _ os.FileMode) error { return nil }

func hasPrivateFilePermissions(_ os.FileInfo) bool { return true }
