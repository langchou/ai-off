# Installs ai-off for Windows. Run this in Terminal as Administrator:
#   irm https://raw.githubusercontent.com/langchou/ai-off/main/install.ps1 | iex
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue'

  $arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
  $file = "ai-off-windows-$arch.exe"
  $url = if ($env:AI_OFF_URL) { $env:AI_OFF_URL } else { 'https://github.com/langchou/ai-off/releases/latest/download' }
  $dir = Join-Path $env:LOCALAPPDATA 'Programs\ai-off'
  $tmp = Join-Path ([IO.Path]::GetTempPath()) "ai-off-$([guid]::NewGuid()).exe"

  try {
    Invoke-WebRequest "$url/$file" -OutFile $tmp -UseBasicParsing
    $sums = (Invoke-WebRequest "$url/checksums.txt" -UseBasicParsing).Content
    if ($sums -is [byte[]]) { $sums = [Text.Encoding]::UTF8.GetString($sums) }
    $line = $sums -split "`n" | Where-Object { $_.Trim().EndsWith("  $file") } | Select-Object -First 1
    $want = "$line".Trim() -split '\s+' | Select-Object -First 1
    if (-not $want -or (Get-FileHash $tmp -Algorithm SHA256).Hash -ne $want) {
      throw 'The download is damaged. Nothing was installed.'
    }
    New-Item -ItemType Directory -Force $dir | Out-Null
    Move-Item -Force $tmp (Join-Path $dir 'ai-off.exe')
  } finally {
    Remove-Item $tmp -ErrorAction SilentlyContinue
  }

  $path = [Environment]::GetEnvironmentVariable('Path', 'User')
  if (($path -split ';') -notcontains $dir) {
    [Environment]::SetEnvironmentVariable('Path', "$path;$dir".TrimStart(';'), 'User')
  }
  if (($env:Path -split ';') -notcontains $dir) { $env:Path += ";$dir" }
  Write-Host "Installed $dir\ai-off.exe"
  Write-Host 'Run: ai-off'
}
