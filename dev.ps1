# dev.ps1 - Anime RSS Downloader Development Script

Write-Host "Starting Anime RSS Downloader Development Environment..." -ForegroundColor Green

$ScriptRoot = $PSScriptRoot
$FrontendPath = Join-Path $ScriptRoot "frontend"

# Check if frontend dependencies are installed
if (-not (Test-Path (Join-Path $FrontendPath "node_modules"))) {
    Write-Host "Frontend dependencies not found. Installing..." -ForegroundColor Yellow
    Push-Location $FrontendPath
    npm install
    Pop-Location
}

# Start Backend Server (cmd/server) in a new window
Write-Host "Launching Backend Server..." -ForegroundColor Cyan

# Detect Air for hot reload
$AirCmd = "go run ./cmd/server" # Default fallback
if (Get-Command "air" -ErrorAction SilentlyContinue) {
    $AirCmd = "air"
    Write-Host "Found 'air' in PATH. Using for hot reload." -ForegroundColor Green
} else {
    try {
        $gopath = go env GOPATH
        if ($gopath) {
             $airPath = Join-Path $gopath.Trim() "bin" "air.exe"
             if (Test-Path $airPath) {
                 $AirCmd = "& '$airPath'"
                 Write-Host "Found 'air' at $airPath. Using for hot reload." -ForegroundColor Green
             }
        }
    } catch {
        Write-Warning "Could not determine GOPATH. Using 'go run'."
    }
}

$backendCmd = "cd '$ScriptRoot'; Write-Host 'Starting Backend Server (port 8080)...'; $AirCmd"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "& { $backendCmd }"

# Start Frontend Dev Server (frontend) in a new window
Write-Host "Launching Frontend Dev Server..." -ForegroundColor Cyan
$frontendCmd = "cd '$FrontendPath'; Write-Host 'Starting Frontend Dev Server...'; npm run dev"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "& { $frontendCmd }"

Write-Host "Development environment started! Check the new windows for logs." -ForegroundColor Green
Write-Host "Backend: http://localhost:8080"
Write-Host "Frontend: usually http://localhost:5173"
