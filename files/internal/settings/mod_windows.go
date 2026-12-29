//go:build windows

package settings

// 0c-ime-mod：「從開著的程式挑選」的清單。設定程式讀設定時由 Items 的 value_labels 帶出，不另加 Tauri 指令，
// 官方改設定程式的 main.rs 時才不會衝突。只帶程式名稱，不帶視窗標題（匯出的狀態摘要會包含設定）。

import (
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32        = windows.NewLazySystemDLL("user32.dll")
	modGetTextLength = modUser32.NewProc("GetWindowTextLengthW")

	modScanMu   sync.Mutex
	modScanPIDs map[uint32]bool
	// NewCallback 的名額有限而且不會釋放，整個行程只建一次。
	modScanCallback = sync.OnceValue(func() uintptr {
		return windows.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
			if windows.IsWindowVisible(hwnd) {
				if n, _, _ := modGetTextLength.Call(uintptr(hwnd)); n > 0 {
					var pid uint32
					if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err == nil && pid != 0 {
						modScanPIDs[pid] = true
					}
				}
			}
			return 1
		})
	})
)

// modOpenApps 列出目前有視窗的程式：{執行檔名稱: 程式名稱}。讀不到時回空清單，不影響其他設定。
func modOpenApps() map[string]string {
	modScanMu.Lock()
	defer modScanMu.Unlock()
	modScanPIDs = map[uint32]bool{}
	_ = windows.EnumWindows(modScanCallback(), nil)
	var list [][2]string
	for pid := range modScanPIDs {
		if path := modProcessPath(pid); path != "" {
			list = append(list, [2]string{filepath.Base(path), modFileDescription(path)})
		}
	}
	return modAppLabels(list)
}

func modProcessPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

// modFileDescription 讀執行檔版本資訊的 FileDescription；沒有時回空字串。
func modFileDescription(path string) string {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return ""
	}
	info := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&info[0])) != nil {
		return ""
	}
	var lang *[2]uint16
	var n uint32
	if windows.VerQueryValue(unsafe.Pointer(&info[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&lang), &n) != nil || n < 4 {
		return ""
	}
	var text *uint16
	key := `\StringFileInfo\` + modHex4(lang[0]) + modHex4(lang[1]) + `\FileDescription`
	if windows.VerQueryValue(unsafe.Pointer(&info[0]), key, unsafe.Pointer(&text), &n) != nil || n == 0 {
		return ""
	}
	return windows.UTF16ToString(unsafe.Slice(text, n))
}
