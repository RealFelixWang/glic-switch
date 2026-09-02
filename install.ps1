# glic-switch one-line installer for Windows
# Usage:
#   irm https://raw.githubusercontent.com/fxw-labs/glic-switch/main/install.ps1 | iex

$ErrorActionPreference = 'Stop'

$Repo = "fxw-labs/glic-switch"
$Binary = "glic-switch.exe"

function Write-Info($msg) {
    Write-Host "==> " -ForegroundColor Cyan -NoNewline
    Write-Host $msg
}

function Write-Success($msg) {
    Write-Host "✅ " -ForegroundColor Green -NoNewline
    Write-Host $msg
}

function Write-Warn($msg) {
    Write-Host "⚠️  " -ForegroundColor Yellow -NoNewline
    Write-Host $msg
}

# 1. Detect Architecture
$Arch = if ([System.Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') {
        "arm64"
    } else {
        "amd64"
    }
} else {
    throw "32-bit Windows is not supported. glic-switch requires 64-bit Windows."
}

Write-Info "Detected platform: windows_$Arch"

# 2. Setup download URL & target paths
$ZipName = "glic-switch_windows_$Arch.zip"
$DownloadUrl = "https://github.com/$Repo/releases/latest/download/$ZipName"
$TempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("glic-switch-install-" + [System.Guid]::NewGuid().ToString())
$ZipPath = Join-Path $TempDir $ZipName

$InstallDir = if ($env:GLIC_SWITCH_INSTALL_DIR) {
    $env:GLIC_SWITCH_INSTALL_DIR
} else {
    Join-Path $env:LOCALAPPDATA "Programs\glic-switch"
}

# 3. Create temp directory
New-Item -ItemType Directory -Path $TempDir -Force | Out-Null

try {
    # 4. Download archive
    Write-Info "Downloading $DownloadUrl..."
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $ZipPath -UseBasicParsing

    # 5. Extract
    Write-Info "Extracting $ZipName..."
    Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force

    # 6. Install
    if (-not (Test-Path $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    }

    $ExtractedBinary = Join-Path $TempDir $Binary
    if (-not (Test-Path $ExtractedBinary)) {
        throw "Binary $Binary not found in downloaded package."
    }

    $TargetBinary = Join-Path $InstallDir $Binary
    Copy-Item -Path $ExtractedBinary -Destination $TargetBinary -Force

    Write-Success "Successfully installed $Binary to $InstallDir!"

    # 7. Add to User PATH persistently
    $UserPath = [System.Environment]::GetEnvironmentVariable("Path", "User")
    if ($UserPath -notlike "*$InstallDir*") {
        Write-Info "Adding $InstallDir to user PATH..."
        $NewUserPath = if ([string]::IsNullOrWhiteSpace($UserPath)) {
            $InstallDir
        } else {
            $UserPath.TrimEnd(';') + ";$InstallDir"
        }
        [System.Environment]::SetEnvironmentVariable("Path", $NewUserPath, "User")
        Write-Success "Added to user PATH."
    }

    # Also update current session's PATH
    if ($env:Path -notlike "*$InstallDir*") {
        $env:Path = $env:Path.TrimEnd(';') + ";$InstallDir"
    }

    # 8. Verify
    try {
        $VersionOutput = & $TargetBinary --version
        Write-Info "Installed version: $VersionOutput"
    } catch {
        # ignore verification error if running in restricted env
    }

    Write-Host ""
    Write-Success "Installation complete! Run 'glic-switch on' to enable Gemini in Chrome!"
}
finally {
    # Cleanup temp
    if (Test-Path $TempDir) {
        Remove-Item -Path $TempDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
