# SmartGradle Windows Installer

param(
    [string]$InstallDir = "$env:LOCALAPPDATA\SmartGradle"
)

$Repo = "smartgradle/cli"
$Version = "v0.1.0"

Write-Host "Installing SmartGradle to $InstallDir..." -ForegroundColor Cyan

# Detect architecture
$Arch = if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") { "amd64" } else { "arm64" }
$Platform = "windows"

$TarFile = "smartgradle-$Platform-$Arch.zip"
$Url = "https://github.com/$Repo/releases/download/$Version/$TarFile"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

Write-Host "Downloading $TarFile..."
Invoke-WebRequest -Uri $Url -OutFile "$InstallDir\$TarFile"

Write-Host "Extracting..."
Expand-Archive -Path "$InstallDir\$TarFile" -DestinationPath $InstallDir -Force
Remove-Item "$InstallDir\$TarFile"

# Add to PATH if not already there
$PathEntry = $InstallDir
if ($env:PATH -notlike "*$PathEntry*") {
    [Environment]::SetEnvironmentVariable(
        "PATH",
        "$env:PATH;$PathEntry",
        "User"
    )
    $env:PATH += ";$PathEntry"
}

Write-Host "SmartGradle installed successfully!" -ForegroundColor Green
Write-Host "Run 'smartgradle --version' to verify installation"
