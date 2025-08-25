# build_selected.ps1
$ErrorActionPreference = "Stop"

$ProjectName = "virtual-ci-device"
$ScriptDir = $PSScriptRoot
$ProjectRoot = Split-Path -Path $ScriptDir -Parent
$OutputDir = Join-Path -Path $ProjectRoot -ChildPath "bin"

# Clean old builds
if (Test-Path $OutputDir) {
    Remove-Item -Recurse -Force $OutputDir
}
New-Item -ItemType Directory -Path $OutputDir | Out-Null

# Selected targets
$targets = @(
    "linux/amd64",
    "linux/arm64",
    "windows/amd64",
    "windows/arm64",
    "darwin/amd64",
    "darwin/arm64"
)

# Save original env values
$origGOOS = $env:GOOS
$origGOARCH = $env:GOARCH
$origCGO = $env:CGO_ENABLED

try {
    foreach ($target in $targets) {
        $parts = $target.Split("/")
        $GOOS = $parts[0]
        $GOARCH = $parts[1]

        $binName = "$ProjectName-$GOOS-$GOARCH"
        if ($GOOS -eq "windows") {
            $binName = "$binName.exe"
        }

        Write-Host "Building for $GOOS/$GOARCH ..."

        Push-Location $ProjectRoot
        # Inline env so they don’t leak into session
        $env:GOOS = $GOOS
        $env:GOARCH = $GOARCH
        $env:CGO_ENABLED = "0"

        go build -o (Join-Path -Path $OutputDir -ChildPath $binName) .
        Pop-Location
    }
}
finally {
    # Restore env
    $env:GOOS = $origGOOS
    $env:GOARCH = $origGOARCH
    $env:CGO_ENABLED = $origCGO
}

Write-Host "`n✅ All builds are in $OutputDir/"
