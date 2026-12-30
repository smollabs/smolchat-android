//go:build windows

package app

// Windows does not support syncing directory handles through os.File.Sync.
func syncDir(string) error { return nil }
