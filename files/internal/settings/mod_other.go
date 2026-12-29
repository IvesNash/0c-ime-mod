//go:build !windows

package settings

// 0c-ime-mod：「從開著的程式挑選」只有 Windows 有。
func modOpenApps() map[string]string { return nil }
