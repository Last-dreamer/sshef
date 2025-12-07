# SSHef Windows Installer
# Run this in PowerShell as Administrator

$ErrorActionPreference = "Stop"

Write-Host ""
Write-Host "  ███████╗███████╗██╗  ██╗███████╗███████╗" -ForegroundColor Cyan
Write-Host "  ██╔════╝██╔════╝██║  ██║██╔════╝██╔════╝" -ForegroundColor Cyan
Write-Host "  ███████╗███████╗███████║█████╗  █████╗  " -ForegroundColor Cyan
Write-Host "  ╚════██║╚════██║██╔══██║██╔══╝  ██╔══╝  " -ForegroundColor Cyan
Write-Host "  ███████║███████║██║  ██║███████╗██║     " -ForegroundColor Cyan
Write-Host "  ╚══════╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝     " -ForegroundColor Cyan
Write-Host ""
Write-Host "  SSHef Windows Installer" -ForegroundColor Yellow
Write-Host "  by Muhammad Asim" -ForegroundColor Gray
Write-Host ""

# Check if Go is installed
$goVersion = go version 2>$null
if (-not $goVersion) {
    Write-Host "[!] Go is not installed. Please install Go first:" -ForegroundColor Red
    Write-Host "    https://go.dev/dl/" -ForegroundColor Gray
    Write-Host ""
    Write-Host "    Or use winget: winget install GoLang.Go" -ForegroundColor Gray
    exit 1
}

Write-Host "[✓] Go found: $goVersion" -ForegroundColor Green

# Build the binary
Write-Host "[*] Building SSHef..." -ForegroundColor Yellow
go mod tidy
if ($LASTEXITCODE -ne 0) {
    Write-Host "[!] Failed to download dependencies" -ForegroundColor Red
    exit 1
}

go build -o sshef.exe
if ($LASTEXITCODE -ne 0) {
    Write-Host "[!] Build failed" -ForegroundColor Red
    exit 1
}

Write-Host "[✓] Build successful!" -ForegroundColor Green

# Create install directory
$installDir = "$env:LOCALAPPDATA\Programs\sshef"
if (-not (Test-Path $installDir)) {
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
}

# Copy binary
Copy-Item "sshef.exe" "$installDir\sshef.exe" -Force
Write-Host "[✓] Installed to: $installDir\sshef.exe" -ForegroundColor Green

# Add to PATH if not already there
$currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($currentPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$currentPath;$installDir", "User")
    Write-Host "[✓] Added to PATH" -ForegroundColor Green
    Write-Host ""
    Write-Host "[!] Please restart your terminal for PATH changes to take effect" -ForegroundColor Yellow
} else {
    Write-Host "[✓] Already in PATH" -ForegroundColor Green
}

Write-Host ""
Write-Host "Installation complete! Usage:" -ForegroundColor Green
Write-Host "  sshef add myserver     # Add a connection" -ForegroundColor Gray
Write-Host "  sshef list             # List all connections" -ForegroundColor Gray
Write-Host "  sshef connect myserver # Connect to server" -ForegroundColor Gray
Write-Host "  sshef connect          # Interactive browser" -ForegroundColor Gray
Write-Host ""
