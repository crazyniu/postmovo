# Installs the PostMovo command-line tool on Windows:
#   irm https://postmovo.com/install.ps1 | iex
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue'

  # Kept equal to packages/cli/package.json by scripts/postmovo-cli-release.test.mjs.
  $version = '1.0.0'
  $downloads = "https://github.com/crazyniu/postmovo/releases/download/cli-v$version"

  if (-not [Environment]::Is64BitOperatingSystem) {
    throw 'PostMovo needs 64-bit Windows.'
  }

  $dir = if ($env:POSTMOVO_INSTALL_DIR) { $env:POSTMOVO_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\PostMovo' }
  New-Item -ItemType Directory -Force -Path $dir | Out-Null

  foreach ($name in 'postmovo', 'postmovo-mcp') {
    $asset = "$name-windows-amd64.exe"
    $file = Join-Path $dir "$name.exe"
    $download = "$file.download"
    Write-Host "Downloading $name $version"
    Invoke-WebRequest -UseBasicParsing -Uri "$downloads/$asset" -OutFile $download
    Invoke-WebRequest -UseBasicParsing -Uri "$downloads/$asset.sha256" -OutFile "$download.sha256"
    $expected = ((Get-Content -Raw "$download.sha256").Trim() -split '\s+')[0]
    $actual = (Get-FileHash -Algorithm SHA256 $download).Hash
    Remove-Item "$download.sha256"
    if ($actual -ne $expected) {
      Remove-Item $download
      throw "$asset does not match its checksum."
    }
    Move-Item -Force $download $file
  }

  $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
  if (($userPath -split ';') -notcontains $dir) {
    [Environment]::SetEnvironmentVariable('Path', (@($userPath, $dir) -ne '' -join ';'), 'User')
  }
  if (($env:Path -split ';') -notcontains $dir) { $env:Path = "$env:Path;$dir" }

  Write-Host "Installed postmovo and postmovo-mcp in $dir"
  Write-Host 'Next: postmovo auth login'
}
