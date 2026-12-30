<#
.SYNOPSIS
  Installs gogent on Windows.

.DESCRIPTION
  This script downloads the latest release of gogent from GitHub, extracts the binary, and adds it to the user PATH.

.PARAMETER tag
  Optional. Specify tag to install.
  Defaults to the latest tag

.PARAMETER to
  Optional. Specify location to install the binary.
  Defaults to ~/bin/

.EXAMPLE
  install.ps1

.EXAMPLE
  install.ps1 -Tag v0.1.0 -To ./local/dir

.NOTES
  View help with
  Get-Help ./PATH_TO_SCRIPT -Full

  Requires gh CLI to be installed and authenticated with EMU account. 
  Install it from https://cli.github.com/ then run gh auth login to authenticate.

.LINK
  https://cli.github.com/
#>
param(
  [Parameter(
    Mandatory = $false,
    ValueFromPipeline = $false,
    ValueFromPipelineByPropertyName = $true,
    HelpMessage = "Specify tag to install. Defaults to latest tag."
  )]
  [string] $Tag = "latest",

  [Parameter(
    Mandatory = $false,
    ValueFromPipeline = $false,
    ValueFromPipelineByPropertyName = $true,
    HelpMessage = "Specify install location."
  )]
  [string] $To = "$HOME\.gogent\bin"
)
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"   # speeds up Invoke-WebRequest on Windows PowerShell 5.1

$Repo = "dworthen/gogent"

function Get-Platform {
  $arch = $env:PROCESSOR_ARCHITECTURE
  switch ($arch) {
    "AMD64" { return "win-x64" }
    "ARM64" { return "win-arm64" }
    default {
      Write-Error "Unsupported architecture: $arch"
      exit 1
    }
  }
}

function Download-Binary {
  $assetPattern = "$platform.zip"
  $tempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("gogent-download-" + [System.Guid]::NewGuid().ToString("N"))
  New-Item -ItemType Directory -Path $tempDir | Out-Null

  try {
    $api = if ($Tag -eq "latest") { "https://api.github.com/repos/$Repo/releases/latest" }
        else { "https://api.github.com/repos/$Repo/releases/tags/$Tag" }

    $headers = @{ "User-Agent" = "pwsh"; "Accept" = "application/vnd.github+json" }
    if ($env:GITHUB_TOKEN) { $headers.Authorization = "Bearer $env:GITHUB_TOKEN" }

    $release = Invoke-RestMethod -Uri $api -Headers $headers
    $asset = $release.assets | Where-Object { $_.name -like $assetPattern } | Select-Object -First 1
    if (-not $asset) { throw "No asset matching '$assetPattern' in $Repo $($release.tag_name)" }

    $archive = Join-Path $tempDir $asset.name
    Write-Host "Downloading $($asset.name) from $($release.tag_name) of $Repo..."
    $downloadHeaders = @{ "User-Agent" = "pwsh"; "Accept" = "application/octet-stream" }
    if ($env:GITHUB_TOKEN) { $downloadHeaders.Authorization = "Bearer $env:GITHUB_TOKEN" }
    Write-Host $asset.url
    Invoke-WebRequest -Uri $asset.url -OutFile $archive -Headers $downloadHeaders -UseBasicParsing

    if (-not (Test-Path $archive)) {
      Write-Error "Download produced no file"
      exit 1
    }

    Write-Host "Extracting..."
    Expand-Archive -Path $archive -DestinationPath $tempDir -Force
    $exe = Get-ChildItem -Path $tempDir -Filter "gogent.exe" -Recurse | Select-Object -First 1

    if ($exe) {
      New-Item -ItemType Directory -Force -Path $To | Out-Null
      Move-Item -Force $exe.FullName $To
      Write-Host "gogent.exe installed to $To"
    }
    else {
      Write-Error "gogent.exe not found inside $asset"
      exit 1
    }
  }
  finally {
    Remove-Item -Recurse -Force $tempDir -ErrorAction SilentlyContinue
  }
}

function Add-To-Path {
  $userPath = [Environment]::GetEnvironmentVariable("PATH", "User")
  $binDirResolved = (Resolve-Path $To).Path

  if ($userPath -split ";" | ForEach-Object { $_.TrimEnd("\") } | Where-Object { $_ -eq $binDirResolved.TrimEnd("\") }) {
    Write-Host "$binDirResolved is already in user PATH."
  }
  else {
    $newPath = if ($userPath) { "$userPath;$binDirResolved" } else { $binDirResolved }
    [Environment]::SetEnvironmentVariable("PATH", $newPath, "User")
    $env:PATH = "$env:PATH;$binDirResolved"
    Write-Host "Added $binDirResolved to user PATH."
  }
}

$platform = Get-Platform
Write-Host "Detected platform: $platform"

Download-Binary
Add-To-Path

Write-Host "gogent installed successfully! Restart your terminal and then run 'gogent --help' to get started."

