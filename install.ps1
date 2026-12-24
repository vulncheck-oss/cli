$ErrorActionPreference = 'Stop'

# Read the OS architecture (not the process architecture — PROCESSOR_ARCHITEW6432
# is set when a 32-bit PowerShell is running on a 64-bit OS).
$procArch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($procArch.ToUpper()) {
    "AMD64" { "amd64" }
    "X86"   { "386" }
    "ARM64" { "arm64" }
    default {
        Write-Error "Unsupported Windows architecture: $procArch (supported: AMD64, X86, ARM64)"
        exit 1
    }
}
$latestRelease = Invoke-RestMethod -Uri "https://api.github.com/repos/vulncheck-oss/cli/releases/latest"
$asset = $latestRelease.assets | Where-Object { $_.name -like "*windows_$arch.zip" } | Select-Object -First 1

if (-not $asset) {
    Write-Error "No suitable release asset found for Windows $arch"
    exit 1
}

$downloadUrl = $asset.browser_download_url

# The checksum manifest published with the release. Without it the download
# cannot be verified, so nothing is installed.
$checksumAsset = $latestRelease.assets | Where-Object { $_.name -like "*_checksums.txt" } | Select-Object -First 1
if (-not $checksumAsset) {
    Write-Error "Release $($latestRelease.tag_name) has no checksum manifest, so the download cannot be verified"
    exit 1
}

# A fresh, uniquely named working directory. A fixed name under TEMP could
# already hold files from an earlier run or from another program, and the
# search for vulncheck.exe below would pick those up.
$workDir = Join-Path $env:TEMP ("vulncheck-cli-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $workDir | Out-Null
$zipPath = Join-Path $workDir $asset.name
$checksumPath = Join-Path $workDir "checksums.txt"
$extractPath = Join-Path $workDir "extracted"

try {
    Invoke-WebRequest -Uri $downloadUrl -OutFile $zipPath
    Invoke-WebRequest -Uri $checksumAsset.browser_download_url -OutFile $checksumPath

    # Each manifest line is "<sha256>  <filename>"; a leading * on the name
    # marks binary mode.
    $expected = $null
    foreach ($line in Get-Content -Path $checksumPath) {
        $fields = $line.Trim() -split '\s+'
        if ($fields.Count -eq 2 -and $fields[1].TrimStart('*') -eq $asset.name) {
            $expected = $fields[0]
            break
        }
    }
    if (-not $expected) {
        Write-Error "The checksum manifest has no entry for $($asset.name); nothing was installed"
        exit 1
    }

    $actual = (Get-FileHash -Path $zipPath -Algorithm SHA256).Hash
    if ($actual -ine $expected) {
        Write-Error "Checksum mismatch for $($asset.name): expected $expected, got $actual. The download is corrupt or has been tampered with; nothing was installed"
        exit 1
    }
    Write-Host "Checksum verified"

    Expand-Archive -Path $zipPath -DestinationPath $extractPath -Force

    $exePath = Get-ChildItem -Path $extractPath -Filter "vulncheck.exe" -Recurse | Select-Object -First 1 -ExpandProperty FullName

    if (-not $exePath) {
        Write-Error "vulncheck.exe not found in the extracted files"
        exit 1
    }

    $installPath = "$env:LOCALAPPDATA\Programs\vulncheck"
    New-Item -ItemType Directory -Path $installPath -Force | Out-Null

    Move-Item -Path $exePath -Destination $installPath -Force

    # The archive also carries the PowerShell completion script under share\. Install it alongside the
    # binary: without this it ships in the zip, is left behind in TEMP, and the completion path the
    # README documents never exists.
    $shareSrc = Get-ChildItem -Path $extractPath -Directory -Filter "share" -Recurse |
        Select-Object -First 1 -ExpandProperty FullName
    if ($shareSrc) {
        $shareDest = Join-Path $installPath "share"
        if (Test-Path $shareDest) { Remove-Item -Path $shareDest -Recurse -Force }
        Copy-Item -Path $shareSrc -Destination $shareDest -Recurse -Force
    }
}
finally {
    Remove-Item -Path $workDir -Recurse -Force -ErrorAction SilentlyContinue
}

$envPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($envPath -notlike "*$installPath*") {
    [Environment]::SetEnvironmentVariable("Path", "$envPath;$installPath", "User")
}

Write-Host "Vulncheck CLI has been installed to $installPath"
Write-Host "You may need to restart your shell for the changes to take effect"

$completion = Join-Path $installPath "share\powershell\vulncheck.ps1"
if (Test-Path $completion) {
    Write-Host ""
    Write-Host "To enable tab completion, add this to your PowerShell profile:"
    Write-Host "  Add-Content -Path `$PROFILE -Value `". '$completion'`""
}
