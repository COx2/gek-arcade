# Gets the pinned Go on first use and builds tool/ into .toolchain\bin\arcade.exe. Called by arcade.cmd, which passes the name of the command, and by arcade.
# Keep this file in ASCII: Windows PowerShell 5.1 reads files without a BOM in the system's code page.
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue" # the progress bar makes downloads far slower in 5.1

$root = Split-Path -Parent $PSScriptRoot
$toolchain = Join-Path $root ".toolchain"

function Fail([string] $message) {
  [Console]::Error.WriteLine("arcade: $message")
  exit 1
}
function Get-Pin([string] $name) {
  foreach ($line in [IO.File]::ReadAllLines((Join-Path $root "toolchain.env"))) {
    if ($line.StartsWith("$name=")) { return $line.Substring($name.Length + 1).Trim() }
  }
  Fail "toolchain.env has no $name"
}
# Get-FileHash can't be loaded when PSModulePath comes from PowerShell 7, so use .NET directly.
function Get-Sha256([string] $path) {
  $stream = [IO.File]::OpenRead($path)
  try { return [BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash($stream)).Replace("-", "").ToLower() }
  finally { $stream.Close() }
}

# Stop at a typo before getting Go. The same names as in arcade and in tool/main.go, which checks everything else.
# This reads $args, because param() would take a command such as -h for the name of a parameter.
$commands = "setup new start run play build finish pack score exec fmt clean help -h --help"
if ($args.Count -gt 0 -and $args[0] -ne "" -and $commands.Split(" ") -cnotcontains $args[0]) {
  Fail "unknown command `"$($args[0])`". The commands are: $commands"
}

$goVersion = Get-Pin "GO_VERSION"
$goroot = Join-Path $toolchain "go-$goVersion"
$tmp = Join-Path $toolchain "tmp"
[void][IO.Directory]::CreateDirectory($tmp)

# The folder only gets this name after the checksum and the unpacking went well.
if (-not (Test-Path -LiteralPath $goroot)) {
  # The CPU of Windows itself, also from an emulated shell
  $cpu = [Microsoft.Win32.Registry]::GetValue("HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Control\Session Manager\Environment", "PROCESSOR_ARCHITECTURE", "")
  if ($cpu -ne "AMD64" -and $cpu -ne "ARM64") { Fail "no Go for the CPU $cpu" }
  $expected = Get-Pin "GO_SHA256_WINDOWS_$cpu"
  $file = "go$goVersion.windows-$($cpu.ToLower()).zip"
  $stage = Join-Path $tmp ("go." + [guid]::NewGuid().ToString("N").Substring(0, 8))
  try {
    [void][IO.Directory]::CreateDirectory($stage)
    $zip = Join-Path $stage $file
    Write-Host "Downloading $file"
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest "https://go.dev/dl/$file" -OutFile $zip -UseBasicParsing
    $actual = Get-Sha256 $zip
    if ($actual -ne $expected) { throw "SHA-256 of $file is $actual, but toolchain.env says $expected" }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory($zip, $stage)
    if (-not (Test-Path -LiteralPath (Join-Path $stage "go\bin\go.exe"))) { throw "$file has no go\bin\go.exe" }
    # A virus scanner may still have the new files open, so try for a while
    for ($i = 0; ; $i++) {
      try { [IO.Directory]::Move((Join-Path $stage "go"), $goroot); break }
      catch { if ($i -ge 20) { throw }; Start-Sleep -Milliseconds 250 }
    }
  } catch {
    $problem = $_.Exception.Message
  } finally {
    Remove-Item -LiteralPath $stage -Recurse -Force -ErrorAction SilentlyContinue
  }
  if ($problem) { Fail $problem }
}

# The same settings as Env in tool/internal/toolchain/env.go. This process ends right after the build.
Get-ChildItem Env: | Where-Object { $_.Name -like "GO*" } | ForEach-Object { [Environment]::SetEnvironmentVariable($_.Name, $null) }
$env:GOROOT = $goroot
$env:GOTOOLCHAIN = "local"
$env:GOENV = "off"
$env:GOWORK = "off"
$env:GOFLAGS = "-modcacherw"
$env:CGO_ENABLED = "0"
$env:GOPATH = Join-Path $toolchain "gopath"
$env:GOMODCACHE = Join-Path $toolchain "gopath\pkg\mod"
$env:GOCACHE = Join-Path $toolchain "gocache"
$env:TEST_TELEMETRY_DIR = Join-Path $toolchain "telemetry"
$env:TMP = $tmp
$env:TEMP = $tmp
Set-Location -LiteralPath $PSScriptRoot
& (Join-Path $goroot "bin\go.exe") build -buildvcs=false -o (Join-Path $toolchain "bin\arcade.exe") .
if ($LASTEXITCODE -ne 0) { Fail "cannot build tool\" }
exit 0
