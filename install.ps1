$ErrorActionPreference = "Stop"

$Repo = "pranshuparmar/witr"
$InstallDir = Join-Path $env:LOCALAPPDATA "witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")

Write-Host "Installing witr..."

# 1. Get Latest Tag
Write-Host "Fetching latest version..."
# The latest release's page sends on to .../releases/tag/v1.2.3. GitHub's API
# knows the tag too, but answers each address only so often an hour.
$LatestTag = $null
try {
    $Request = [System.Net.WebRequest]::Create("https://github.com/$Repo/releases/latest")
    $Request.AllowAutoRedirect = $false
    $Request.Timeout = 10000
    $Response = $Request.GetResponse()
    if ($Response.Headers["Location"] -match '/releases/tag/([^/]+)$') { $LatestTag = $Matches[1] }
    $Response.Close()
} catch {
    $LatestTag = $null
}
if (-not $LatestTag) {
    $LatestUrl = "https://api.github.com/repos/$Repo/releases/latest"
    try {
        $LatestJson = Invoke-RestMethod -Uri $LatestUrl
        $LatestTag = $LatestJson.tag_name
    } catch {
        Write-Error "Failed to fetch latest release version. check internet connection."
        exit 1
    }
}
Write-Host "Detected latest version: $LatestTag"

# 2. Setup Paths
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    Write-Error "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
    exit 1
}
Write-Host "Detected Architecture: $($env:PROCESSOR_ARCHITECTURE)"
$DownloadUrl = "https://github.com/$Repo/releases/download/$LatestTag/$ZipName"
$ChecksumUrl = "https://github.com/$Repo/releases/download/$LatestTag/SHA256SUMS"
$TempDir = [System.IO.Path]::GetTempPath()
$ZipPath = Join-Path $TempDir $ZipName
$ChecksumPath = Join-Path $TempDir "SHA256SUMS"

# 3. Download
Write-Host "Downloading $DownloadUrl..."
# Windows PowerShell 5.1 spends more time on its progress bar than on the
# download. This script often runs in the user's own session, so put it back.
$OldProgress = $ProgressPreference
$ProgressPreference = "SilentlyContinue"
try {
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $ZipPath
    Invoke-WebRequest -Uri $ChecksumUrl -OutFile $ChecksumPath
} finally {
    $ProgressPreference = $OldProgress
}

# 4. Verify Checksum
Write-Host "Verifying checksum..."
$Hash = Get-FileHash -Algorithm SHA256 $ZipPath
$ExpectedLine = Select-String -Path $ChecksumPath -Pattern $ZipName
if (-not $ExpectedLine) {
    Write-Error "Checksum verification failed: could not find $ZipName in SHA256SUMS"
    Remove-Item $ZipPath, $ChecksumPath -ErrorAction SilentlyContinue
    exit 1
}
$ExpectedHash = $ExpectedLine.Line.Split(' ')[0].Trim()

if ($Hash.Hash.ToLower() -ne $ExpectedHash.ToLower()) {
    Write-Error "Checksum mismatch!`nExpected: $ExpectedHash`nActual:   $($Hash.Hash)"
    Remove-Item $ZipPath, $ChecksumPath -ErrorAction SilentlyContinue
    exit 1
}
Write-Host "Checksum verified."

# 5. Extract/Install
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

# Windows doesn't replace a program that runs, such as the "witr mcp" of an AI
# app, but it can be renamed. The next update removes it.
$Current = Join-Path $InstallDir "witr.exe"
$Old = Join-Path $InstallDir "witr-old-$([DateTime]::Now.Ticks).exe"
Remove-Item (Join-Path $InstallDir "witr-old-*.exe") -ErrorAction SilentlyContinue
if (Test-Path $Current) {
    try {
        [System.IO.File]::Open($Current, "Open", "ReadWrite", "None").Close()
    } catch {
        Move-Item $Current $Old
        Write-Host "witr is running; what runs now stays the old version until it's started again."
    }
}

Write-Host "Extracting to $InstallDir..."
try {
    Expand-Archive -Path $ZipPath -DestinationPath $InstallDir -Force
} catch {
    if (Test-Path $Old) { Move-Item $Old $Current -Force }
    throw
} finally {
    # Cleanup downloads
    Remove-Item $ZipPath, $ChecksumPath -ErrorAction SilentlyContinue
}

# 6. Update PATH
if ($UserPath -notlike "*$InstallDir*") {
    Write-Host "Adding $InstallDir to User Path..."
    $NewPath = "$UserPath;$InstallDir" 
    [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
    $env:Path += ";$InstallDir"
    Write-Host "Path updated. You may need to restart your shell."
} else {
    Write-Host "Install directory already in Path."
}

Write-Host "`nwitr ($LatestTag) installed successfully!"
Write-Host "Try running: witr --help"

# For an AI agent that ran this script; versions before 0.6.0 have no guide.
$Exe = Join-Path $InstallDir "witr.exe"
try { $HasGuide = (& $Exe --help) -match '^  skill ' } catch { $HasGuide = $false }
if ($HasGuide) {
    Write-Host "AI agents: run & `"$Exe`" skill to learn how to use witr"
}
