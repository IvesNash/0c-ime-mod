# 下載並安裝最新的靈犀注音改裝版，並設定每天自動更新。需要系統管理員權限（更新輸入法 DLL）。
#
#   手動安裝／更新：irm https://raw.githubusercontent.com/IvesNash/0c-ime-mod/main/install-mod.ps1 | iex
#   自動更新（排程呼叫）：install-mod.ps1 -Auto
#     有新的改裝版就安裝；官方同版蓋掉改裝版時也會裝回改裝版。要回到官方版請先 -RemoveSchedule。
#   取消自動更新：& "$env:ProgramFiles\0c-ime-mod\install-mod.ps1" -RemoveSchedule
#
# 安全：排程以系統管理員權限執行，所以它執行的腳本與下載暫存都放在只有系統管理員能寫入的
# C:\Program Files\0c-ime-mod。排程用的腳本取自 Release（與安裝包一樣核對雜湊），不直接抓 main 分支。
# 完全不用 GitHub API：沒登入的 API 每小時 60 次算在對外 IP 上，共用 IP 常被別人用光（403）。
# 最新版本看 releases/latest 的轉址，檔案從 releases/download 下載，安裝包檔名從 releases/expanded_assets 頁面讀。
$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$Argv = @($args)
$Repo = "IvesNash/0c-ime-mod"
$Auto = $Argv -contains "-Auto"
$TaskName = "0c-ime-mod 自動更新"
$Zuin = Join-Path $env:LOCALAPPDATA "Zuin"
$LogDir = Join-Path $env:LOCALAPPDATA "0c-ime-mod"   # 只放紀錄
$LogFile = Join-Path $LogDir "update.log"
$ProgDir = Join-Path $env:ProgramFiles "0c-ime-mod"  # 只有系統管理員能寫入
$Self = Join-Path $ProgDir "install-mod.ps1"
$WorkRoot = Join-Path $ProgDir "work"
$Receipt = Join-Path $Zuin "install-receipt.json"
$Updater = Join-Path $Zuin "bin\0c-update.exe"
$ScriptUrl = "https://raw.githubusercontent.com/$Repo/main/install-mod.ps1"
$Headers = @{ "User-Agent" = "0c-ime-mod" }
$DailyAt = "22:47"   # GitHub 每 4 小時檢查官方新版，但排程常延遲到傍晚；晚上檢查，當天出的版本當天裝

function Log($text) {
    $line = "{0:yyyy-MM-dd HH:mm:ss} {1}" -f (Get-Date), $text
    Write-Host $text
    New-Item -ItemType Directory -Force -Path $LogDir | Out-Null
    Add-Content -Path $LogFile -Value $line -Encoding UTF8
}

function InstalledVersion {
    if (-not (Test-Path $Receipt)) { return $null }
    try { return (Get-Content $Receipt -Raw -Encoding UTF8 | ConvertFrom-Json).version } catch { return $null }
}

# 版本的數字部分（0.2.6-mod.2 → 0.2.6）。
function BaseVersion($v) { try { [version](($v -split '-')[0]) } catch { $null } }

# Release 檔案的下載網址（github.com，不經 API）。
function AssetUrl($tag, $name) { "https://github.com/$Repo/releases/download/v$tag/$name" }

# Release 裡安裝包的檔名：讀 github.com 的資產清單頁面（不經 API），讀不到時用 CI 固定的檔名。
function ZipName($tag) {
    try {
        $html = (Invoke-WebRequest "https://github.com/$Repo/releases/expanded_assets/v$tag" -Headers $Headers -UseBasicParsing).Content
        $m = [regex]::Match($html, '/releases/download/v' + [regex]::Escape($tag) + '/([^"/?#]+\.zip)"')
        if ($m.Success) { return [uri]::UnescapeDataString($m.Groups[1].Value) }
    } catch {}
    return "0c-$tag-windows-amd64-preview.zip"
}

# 下載 Release 裡的檔案並核對雜湊；不符就刪掉並中止。
function Fetch($tag, $name, $dir) {
    $path = Join-Path $dir $name
    if ($name -like "*.zip") { Write-Host "下載 $name…" }
    try {
        Invoke-WebRequest (AssetUrl $tag $name) -OutFile $path -Headers $Headers -UseBasicParsing
        $content = (Invoke-WebRequest (AssetUrl $tag "$name.sha256") -Headers $Headers -UseBasicParsing).Content
    } catch { throw "Release v$tag 下載 $name 失敗：$($_.Exception.Message)" }
    if ($content -is [byte[]]) { $content = [Text.Encoding]::UTF8.GetString($content) }
    $expected = ($content.Trim() -split '\s+')[0].ToLower()
    $actual = (Get-FileHash $path -Algorithm SHA256).Hash.ToLower()
    if ($expected -ne $actual) { Remove-Item $path -Force; throw "$name 雜湊不符，已刪除" }
    return $path
}

# 排程是否已經是新的設定（執行 Program Files 裡的腳本、每天一次）。
function ScheduleOk {
    $task = Get-ScheduledTask -TaskName $TaskName -ErrorAction SilentlyContinue
    if (-not $task -or -not (Test-Path $Self)) { return $false }
    if (-not (($task.Actions | Select-Object -First 1).Arguments -like "*$Self*")) { return $false }
    if ($task.Triggers | Where-Object { $_.Repetition -and $_.Repetition.Interval }) { return $false }
    # 每天的時間改過（舊版 10:47）就重建排程。
    $daily = $task.Triggers | Where-Object { $_.CimClass.CimClassName -eq "MSFT_TaskDailyTrigger" } | Select-Object -First 1
    return [bool]($daily -and $daily.StartBoundary -like "*T$($DailyAt):00*")
}

# 不經 API 查最新 Release 的標籤（github.com/…/releases/latest 會轉址到 /releases/tag/vX）。
# 沒登入的 GitHub API 每小時有次數限制（曾出現 403），大多數「已經是最新」的檢查用這個就夠，不呼叫 API。
function LatestTag {
    try {
        $req = [Net.HttpWebRequest]::Create("https://github.com/$Repo/releases/latest")
        $req.Method = "HEAD"; $req.AllowAutoRedirect = $false; $req.UserAgent = "0c-ime-mod"; $req.Timeout = 30000
        $resp = $req.GetResponse()
        try { $loc = $resp.Headers["Location"] } finally { $resp.Close() }
        if ($loc -match '/releases/tag/v([^/?#]+)$') { return $Matches[1] }
    } catch {}
    return $null
}

# 把（已核對雜湊的）腳本放進 Program Files，建立每天的排程，並清掉舊版留在使用者資料夾的檔案。
function InstallSchedule($script) {
    Copy-Item $script $Self -Force
    $action = New-ScheduledTaskAction -Execute "powershell.exe" -Argument "-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File `"$Self`" -Auto"
    $daily = New-ScheduledTaskTrigger -Daily -At $DailyAt
    $logon = New-ScheduledTaskTrigger -AtLogOn -User "$env:USERDOMAIN\$env:USERNAME"
    $principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Highest
    $settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Hours 1)
    Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger @($daily, $logon) -Principal $principal -Settings $settings -Force | Out-Null
    if (Test-Path $Updater) { & $Updater mode manual | Out-Null }   # 免得官方自動更新蓋掉改裝版
    # 舊版放在使用者可寫入位置的腳本與暫存（排程已改指向 Program Files 之後才刪）。
    foreach ($old in "install-mod.ps1", "admin-steps.ps1") {
        Remove-Item (Join-Path $LogDir $old) -Force -ErrorAction SilentlyContinue
    }
    Get-ChildItem $env:TEMP -Directory -Filter "0c-ime-mod-*" -ErrorAction SilentlyContinue |
        Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
}

function Main {
    $admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
        [Security.Principal.WindowsBuiltInRole]::Administrator)
    if (-not $admin) {
        if ($Auto) { Log "沒有系統管理員權限，略過自動更新"; return }
        # 整個腳本以系統管理員身分重新執行，不經過使用者可寫入的中繼檔案。
        Write-Host "需要系統管理員權限，請在跳出的視窗按「是」。"
        if ($PSCommandPath) {
            $argLine = "-NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`" -Pause " + ($Argv -join " ")
        } else {
            $cmd = "irm '$ScriptUrl' -Headers @{ 'User-Agent' = '0c-ime-mod' } | iex; Read-Host '按 Enter 結束'"
            $argLine = "-NoProfile -ExecutionPolicy Bypass -EncodedCommand " + [Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($cmd))
        }
        Start-Process powershell.exe -Verb RunAs -Wait -ArgumentList $argLine
        return
    }

    if ($Argv -contains "-RemoveSchedule") {
        Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false -ErrorAction SilentlyContinue
        if (Test-Path $ProgDir) { Remove-Item $ProgDir -Recurse -Force -ErrorAction SilentlyContinue }
        Write-Host "已取消自動更新。"
        return
    }

    $installed = InstalledVersion

    # 開機剛登入時網路可能還沒好：自動更新最多等 3 分鐘再放棄。
    $latest = $null
    for ($try = 1; -not $latest; $try++) {
        $latest = LatestTag
        if (-not $latest) {
            if (-not $Auto -or $try -ge 6) {
                Log "無法取得最新版本（連不到 github.com）"
                if ($Auto) { return } else { throw "無法取得最新版本" }
            }
            Start-Sleep -Seconds 30
        }
    }

    # 要不要安裝改裝版
    $install = $false
    if ($installed -eq $latest) {
        if (-not $Auto) { Write-Host "已經是最新的改裝版 $latest。" }
    } elseif ($Auto -and -not $installed) {
        Log "找不到已安裝的靈犀注音，不自動更新"
    } elseif ($Auto -and $installed -notlike "*-mod.*") {
        # 官方版蓋掉了改裝版（例如在設定程式按了更新）：官方版不比改裝版的基礎版本新時，自動把改裝版裝回去。
        # 官方版比較新時，等 GitHub 做出對應的改裝版再裝。
        $mine = BaseVersion $installed; $theirs = BaseVersion $latest
        if (-not $mine -or -not $theirs -or $mine -gt $theirs) { Log "目前是官方版 $installed，改裝版 $latest 還沒跟上，先不更新" }
        else { Log "官方版 $installed 蓋掉了改裝版，裝回改裝版"; $install = $true }
    } else {
        $install = $true
    }

    # 手動執行、安裝新版、或排程還是舊設定時，都從這個 Release 更新排程腳本。
    $schedule = (-not $Auto) -or $install -or -not (ScheduleOk)
    if (-not $install -and -not $schedule) { return }

    New-Item -ItemType Directory -Force -Path $WorkRoot | Out-Null
    $work = Join-Path $WorkRoot "v$latest"
    if (Test-Path $work) { Remove-Item $work -Recurse -Force }
    New-Item -ItemType Directory -Force -Path $work | Out-Null
    try {
        if ($schedule) {
            InstallSchedule (Fetch $latest "install-mod.ps1" $work)
            if (-not $Auto) { Log "排程已設定：每天 $DailyAt 與登入時檢查改裝版更新" }
        }
        if ($install) {
            Log "安裝改裝版 $latest（目前 $installed）"
            $zip = Fetch $latest (ZipName $latest) $work
            $bundle = Join-Path $work "bundle"
            Expand-Archive $zip -DestinationPath $bundle
            Get-ChildItem $bundle -Recurse | Unblock-File
            $inner = Get-ChildItem $bundle -Recurse -Filter install.ps1 | Select-Object -First 1
            if (-not $inner) { throw "安裝包裡沒有 install.ps1" }
            $bundleDir = $inner.Directory.FullName
            # 改裝版的版本號（0.2.6-mod.2）照版本規則比官方同版（0.2.6）舊，要明確允許「降級」。
            & (Join-Path $bundleDir "0c-update.exe") install -bundle $bundleDir -channel internal-preview -allow-downgrade
            if ($LASTEXITCODE -ne 0) { throw "安裝失敗，請查看上方錯誤" }
            $now = InstalledVersion
            if ($now -eq $latest) { Log "改裝版 $latest 安裝完成" }
            else { Log "改裝版 $latest 安裝失敗（目前仍是 $now），請把安裝視窗的錯誤訊息截圖" }
        }
    } catch {
        Log "更新出錯：$($_.Exception.Message)"
        if (-not $Auto) { throw }
    } finally {
        Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
    }
}

try { Main } finally { if ($Argv -contains "-Pause") { Read-Host "按 Enter 結束" } }
