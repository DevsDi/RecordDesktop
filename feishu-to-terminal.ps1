Add-Type -AssemblyName System.Windows.Forms
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$logPath = "$env:USERPROFILE\.lark-channel\profiles\claude\logs\bridge-*.jsonl"
Write-Host "Listening Feishu messages..." -ForegroundColor Green
$logFile = Get-ChildItem $logPath | Sort-Object LastWriteTime -Descending | Select-Object -First 1
if (-not $logFile) {
    Write-Host "Log file not found" -ForegroundColor Red
    exit 1
}
Write-Host "Log: $($logFile.FullName)" -ForegroundColor Cyan
$enterKey = '{ENTER}'
Get-Content $logFile.FullName -Wait -Tail 0 -Encoding UTF8 | ForEach-Object {
    $line = $_
    if ($line.Contains('"phase":"intake"') -and $line.Contains('"event":"enter"')) {
        $start = $line.IndexOf('"preview":"')
        if ($start -ge 0) {
            $start = $start + 11
            $end = $line.IndexOf('"', $start)
            if ($end -gt $start) {
                $preview = $line.Substring($start, $end - $start)
                Write-Host "MSG: $preview" -ForegroundColor Green
                [System.Windows.Forms.SendKeys]::SendWait($preview)
                [System.Windows.Forms.SendKeys]::SendWait($enterKey)
            }
        }
    }
}
