# 0c-ime-mod

個人用的[靈犀注音](https://github.com/0c-biggo/0c-ime)改裝。官方出新版時自動套用修改、編譯成安裝包。

## 改了什麼

- **切換中英時結束組字**：按 Shift 切換時，懸浮的組字視窗直接關掉，之後的按鍵交給程式。
- **大寫字母與數字注音後接中文補救**：中英混打時打「輸入P的話」、「AE製作」（`AE54作` → `AE製作`）、「AE之前」等英文後緊接注音會自動切開成中文；仍留在數字的按鍵（如 `AE54`、`AE54的`）按 `↓` 也可直接選中文並學習；「我的詞彙」加入的英文詞（如 `AE`）也會直接當英文前段切開。
- **一律從英文開始的程式**：清單裡的程式（例如 AfterFX.exe）一開就是英文。

設定在「靈犀注音設定 → 中英切換（改裝）」。

原則：以官方最新版為主，只改官方做不到的。Shift＋- 打底線改用官方的「Shift＋符號打半形」（鍵盤與符號頁）。官方已經做到的就拿掉，例如英文模式在 AE、Photoshop 畫布上的快捷鍵（官方 0.2.7 起直接交給程式）。

## 安裝

在 PowerShell 執行一次（會跳出系統管理員確認）：

```powershell
irm https://raw.githubusercontent.com/IvesNash/0c-ime-mod/main/install-mod.ps1 | iex
```

安裝後會建立 Windows 排程「0c-ime-mod 自動更新」：每天 22:47 與登入時檢查，有新的改裝版就自動安裝；在設定程式手動裝了官方同版、蓋掉改裝版時，也會自動裝回改裝版（紀錄在 `%LOCALAPPDATA%\0c-ime-mod\update.log`）。0c 內建的官方自動更新會改成手動，免得官方版蓋掉改裝版。

排程以系統管理員權限執行，所以它用的腳本和下載暫存都放在只有系統管理員能改的 `C:\Program Files\0c-ime-mod`；腳本取自 Release 並核對雜湊，不直接抓 main 分支。

- 取消自動更新：`powershell -File "$env:ProgramFiles\0c-ime-mod\install-mod.ps1" -RemoveSchedule`
- 回到官方版：先取消自動更新（上一行），再從官網重新安裝。

## 運作方式

- `patches/`：對官方原始碼的修改。
- `.github/workflows/build.yml`：每 4 小時檢查官方最新版，套用 patch、編譯、發布 Release。
- `MOD_VERSION`：改了 patch 就加 1，會重新發布。
- patch 套不上（官方改到同一段程式）時，Actions 會失敗並寄信通知；舊的改裝版照常能用。
