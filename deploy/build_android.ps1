<#
.SYNOPSIS
    Reproducible Android release APK builder for HE KETIYAMA.

.DESCRIPTION
    Resolves frontend/pubspec.yaml version, optionally passes
    --dart-define=DISCOVER_API_BASE_URL=..., runs `flutter pub get` and
    `flutter build apk --release` in frontend/, and prints the APK path,
    version, size in MB, and SHA256 checksum.

.PARAMETER DiscoverApiBaseUrl
    Optional Discover Proxy API base URL (falls back to $env:DISCOVER_API_BASE_URL).

.PARAMETER FlutterBin
    Optional path or command name for Flutter (auto-detects `flutter` on PATH
    or C:\Users\orden\flutter\bin\flutter.bat).

.PARAMETER DryRun
    Prints resolved configuration and commands without executing the build.
#>
[CmdletBinding()]
param(
    [Parameter()]
    [string]$DiscoverApiBaseUrl = '',

    [Parameter()]
    [string]$FlutterBin = '',

    [Parameter()]
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
$frontendDir = Join-Path $repoRoot 'frontend'
$pubspecPath = Join-Path $frontendDir 'pubspec.yaml'
$apkPath = Join-Path $frontendDir 'build\app\outputs\flutter-apk\app-release.apk'

if (-not (Test-Path -LiteralPath $pubspecPath)) {
    throw "Missing frontend/pubspec.yaml at: $pubspecPath"
}

$pubspecContent = Get-Content -LiteralPath $pubspecPath -Raw
if ($pubspecContent -match '(?m)^version:\s*([^\r\n#]+)') {
    $appVersion = $Matches[1].Trim()
} else {
    throw "Could not parse 'version:' from $pubspecPath"
}

$effectiveBaseUrl = $DiscoverApiBaseUrl
if ([string]::IsNullOrWhiteSpace($effectiveBaseUrl)) {
    $effectiveBaseUrl = [Environment]::GetEnvironmentVariable('DISCOVER_API_BASE_URL')
}
if ($null -eq $effectiveBaseUrl) {
    $effectiveBaseUrl = ''
} else {
    $effectiveBaseUrl = $effectiveBaseUrl.Trim()
}

$defaultWindowsFlutter = 'C:\Users\orden\flutter\bin\flutter.bat'
$resolvedFlutter = ''

if (-not [string]::IsNullOrWhiteSpace($FlutterBin)) {
    $resolvedFlutter = $FlutterBin.Trim()
} else {
    $pathCmd = Get-Command flutter -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($null -ne $pathCmd -and -not [string]::IsNullOrWhiteSpace($pathCmd.Source)) {
        $resolvedFlutter = $pathCmd.Source
    } else {
        $defaultExists = $false
        try {
            $defaultExists = Test-Path -LiteralPath $defaultWindowsFlutter -ErrorAction Stop
        } catch {
            $defaultExists = $false
        }
        if ($defaultExists) {
            $resolvedFlutter = $defaultWindowsFlutter
        }
    }
}

if ([string]::IsNullOrWhiteSpace($resolvedFlutter)) {
    if ($DryRun) {
        $resolvedFlutter = $defaultWindowsFlutter
        Write-Warning "Flutter binary not detected/accessible in this shell; previewing with default path: $resolvedFlutter"
    } else {
        throw "Flutter executable not found. Pass -FlutterBin or ensure 'flutter' is on PATH or at $defaultWindowsFlutter."
    }
} elseif (-not $DryRun) {
    if ($resolvedFlutter.Contains('\') -or $resolvedFlutter.Contains('/')) {
        if (-not (Test-Path -LiteralPath $resolvedFlutter)) {
            throw "Specified Flutter binary does not exist: $resolvedFlutter"
        }
    } elseif ($null -eq (Get-Command $resolvedFlutter -ErrorAction SilentlyContinue)) {
        throw "Specified Flutter command was not found on PATH: $resolvedFlutter"
    }
}

$buildArgs = @('build', 'apk', '--release')
if (-not [string]::IsNullOrWhiteSpace($effectiveBaseUrl)) {
    $buildArgs += "--dart-define=DISCOVER_API_BASE_URL=$effectiveBaseUrl"
}

Write-Output "HE KETIYAMA Android Release Build"
Write-Output "  Version        : $appVersion"
Write-Output "  Frontend Dir   : $frontendDir"
Write-Output "  Flutter Bin    : $resolvedFlutter"
if (-not [string]::IsNullOrWhiteSpace($effectiveBaseUrl)) {
    Write-Output "  Discover URL   : $effectiveBaseUrl"
} else {
    Write-Output "  Discover URL   : (default from DiscoverApiClient)"
}

if ($DryRun) {
    Write-Output "[DRY RUN] Would execute in '$frontendDir':"
    Write-Output "[DRY RUN]   & `"$resolvedFlutter`" pub get"
    Write-Output "[DRY RUN]   & `"$resolvedFlutter`" $($buildArgs -join ' ')"
    Write-Output "[DRY RUN] Expected APK : $apkPath"
    return
}

Push-Location -LiteralPath $frontendDir
try {
    Write-Output "Running flutter pub get..."
    & $resolvedFlutter pub get
    if ($LASTEXITCODE -ne 0) {
        throw "flutter pub get failed with exit code $LASTEXITCODE"
    }

    Write-Output "Running flutter $($buildArgs -join ' ')..."
    & $resolvedFlutter @buildArgs
    if ($LASTEXITCODE -ne 0) {
        throw "flutter build apk --release failed with exit code $LASTEXITCODE"
    }
} finally {
    Pop-Location
}

if (-not (Test-Path -LiteralPath $apkPath)) {
    throw "Release build completed, but expected APK was not found at: $apkPath"
}

$apkFile = Get-Item -LiteralPath $apkPath
$sizeMb = [Math]::Round($apkFile.Length / 1MB, 2)
$sha256 = (Get-FileHash -LiteralPath $apkPath -Algorithm SHA256).Hash

Write-Output ""
Write-Output "Release APK Ready:"
Write-Output "  APK Path : $($apkFile.FullName)"
Write-Output "  Version  : $appVersion"
Write-Output "  Size     : $sizeMb MB ($($apkFile.Length) bytes)"
Write-Output "  SHA256   : $sha256"
