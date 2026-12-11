# Fixed current-user location and one exact commit. No arbitrary root, scan,
# recursive removal, configuration reads, process termination or elevation.
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
function Assert-RegularCachePath([string]$path, [bool]$directory) {
  $item = Get-Item -LiteralPath $path -Force
  if (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) { throw 'reparse-point' }
  if ($item.PSIsContainer -ne $directory) { throw 'unexpected-path-type' }
}
function Read-CacheOwner($stream) {
  if ($stream.Length -gt 4096) { throw 'invalid-owner' }
  $reader = [IO.StreamReader]::new($stream, [Text.Encoding]::UTF8, $true, 1024, $true)
  try { $text = $reader.ReadToEnd() } finally { $reader.Dispose() }
  $values = [Collections.Generic.Dictionary[string,string]]::new([StringComparer]::OrdinalIgnoreCase)
  $section = $false
  foreach ($line in ($text -split '\r?\n')) {
    $line = $line.Trim()
    if (!$line) { continue }
    if ($line -ceq '[Candidate]' -and !$section) { $section = $true; continue }
    if (!$section -or !($line -match '^(Protocol|AppId|Commit|InstallerHash)=(.*)$')) { throw 'invalid-owner' }
    if ($values.ContainsKey($Matches[1])) { throw 'invalid-owner' }
    $values.Add($Matches[1], $Matches[2])
  }
  if ($values.Count -ne 4) { throw 'invalid-owner' }
  return ,$values
}
function Invoke-CacheMaintenance {
  $commit = $env:LP_CACHE_COMMIT
  if ($commit -cnotmatch '^[a-f0-9]{40}$' -or $env:LP_CACHE_APPLY -cnotmatch '^(yes|no)$') { throw 'invalid-arguments' }
  $report = [ordered]@{commit=$commit;state='preserved';reason='io-error';copiedInstaller=$false}
  $lease = $null; $owner = $null; $copy = $null; $deleting = $false
  try {
    $local = [Environment]::GetFolderPath('LocalApplicationData')
    if (![IO.Path]::IsPathRooted($local) -or $local.StartsWith('\\')) { throw 'unsupported-location' }
    $base = Join-Path $local '@CACHE_ROOT@'
    $leaf = Join-Path $base $commit
    # Check every ancestor before consulting any marker or following a link.
    $ancestor = $local
    while ($ancestor) { Assert-RegularCachePath $ancestor $true; $ancestor = [IO.Path]::GetDirectoryName($ancestor) }
    if (!(Test-Path -LiteralPath $base)) { $report.state='absent'; $report.reason='not-found'; return $report }
    Assert-RegularCachePath $base $true
    if (!(Test-Path -LiteralPath $leaf)) { $report.state='absent'; $report.reason='not-found'; return $report }
    Assert-RegularCachePath $leaf $true
    $ownerPath = Join-Path $leaf '@OWNER_FILE@'; $leasePath = Join-Path $leaf '@LEASE_FILE@'; $copyPath = Join-Path $leaf 'installer.exe'
    $names = @([IO.Directory]::EnumerateFileSystemEntries($leaf) | ForEach-Object { [IO.Path]::GetFileName($_) })
    if (@($names | Where-Object { $_ -cnotin @('@OWNER_FILE@','@LEASE_FILE@','installer.exe') }).Count) { throw 'unexpected-files' }
    if ('@OWNER_FILE@' -cnotin $names -or '@LEASE_FILE@' -cnotin $names) { throw 'unproven-ownership' }
    foreach ($name in $names) { Assert-RegularCachePath (Join-Path $leaf $name) $false }
    # This shares the installer's exclusive lease, including while hashing.
    try { $lease = [IO.File]::Open($leasePath, [IO.FileMode]::Open, [IO.FileAccess]::ReadWrite, [IO.FileShare]::None) } catch { throw 'busy-or-inaccessible' }
    if ($lease.Length -ne 0) { throw 'changed-lease' }
    # Write access prevents a cached EXE from being loaded as a new image.
    # Delete sharing lets this operation remove the checked files while held.
    try {
      $owner = [IO.File]::Open($ownerPath, [IO.FileMode]::Open, [IO.FileAccess]::ReadWrite, [IO.FileShare]::Delete)
      if ('installer.exe' -cin $names) { $copy = [IO.File]::Open($copyPath, [IO.FileMode]::Open, [IO.FileAccess]::ReadWrite, [IO.FileShare]::Delete) }
    } catch { throw 'busy-or-inaccessible' }
    $identity = Read-CacheOwner $owner
    if ($identity['Protocol'] -cne '@PROTOCOL@') { throw 'legacy-protocol' }
    if ($identity['AppId'] -cne '@APP_ID@' -or $identity['Commit'] -cne $commit -or $identity['InstallerHash'] -cnotmatch '^[a-fA-F0-9]{64}$') { throw 'invalid-owner' }
    if ($copy) {
      if ($copy.Length -le 0 -or $copy.Length -gt 536870912) { throw 'invalid-copy' }
      $hash = [Security.Cryptography.SHA256]::Create()
      try { $digest = [BitConverter]::ToString($hash.ComputeHash($copy)).Replace('-','').ToLowerInvariant() } finally { $hash.Dispose() }
      if ($digest -ine $identity['InstallerHash']) { throw 'changed-copy' }
      $report.copiedInstaller = $true
    }
    Assert-RegularCachePath $base $true; Assert-RegularCachePath $leaf $true
    foreach ($name in $names) { Assert-RegularCachePath (Join-Path $leaf $name) $false }
    $now = @([IO.Directory]::EnumerateFileSystemEntries($leaf) | ForEach-Object { [IO.Path]::GetFileName($_) } | Sort-Object)
    if (($now -join "`n") -cne (($names | Sort-Object) -join "`n")) { throw 'changed-contents' }
    $report.state='ready'; $report.reason='verified'
    if ($env:LP_CACHE_APPLY -ceq 'no') { return $report }
    $deleting = $true
    if ($copy) { [IO.File]::Delete($copyPath); $copy.Dispose(); $copy = $null }
    [IO.File]::Delete($ownerPath); $owner.Dispose(); $owner = $null
    $lease.Dispose(); $lease = $null
    Assert-RegularCachePath $leasePath $false
    if ((Get-Item -LiteralPath $leasePath -Force).Length -ne 0) { throw 'changed-lease' }
    [IO.File]::Delete($leasePath)
    if (![IO.Directory]::EnumerateFileSystemEntries($leaf).GetEnumerator().MoveNext()) { [IO.Directory]::Delete($leaf) }
    if (![IO.Directory]::EnumerateFileSystemEntries($base).GetEnumerator().MoveNext()) { [IO.Directory]::Delete($base) }
    $report.state='removed'; $report.reason='verified-removal'
    return $report
  } catch {
    $known = @('reparse-point','unexpected-path-type','unsupported-location','unexpected-files','unproven-ownership','busy-or-inaccessible','changed-lease','invalid-owner','legacy-protocol','invalid-copy','changed-copy','changed-contents')
    $report.state='preserved'
    $report.reason = if ($deleting) { 'partial-cleanup' } elseif ($_.Exception.Message -cin $known) { $_.Exception.Message } else { 'io-error' }
    return $report
  } finally {
    if ($copy) { $copy.Dispose() }; if ($owner) { $owner.Dispose() }; if ($lease) { $lease.Dispose() }
  }
}
Invoke-CacheMaintenance | ConvertTo-Json -Compress
