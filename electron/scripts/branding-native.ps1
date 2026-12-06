$ErrorActionPreference = 'Stop'
$expected = $env:LP_BRAND_EXPECTED | ConvertFrom-Json
$info = [System.Diagnostics.FileVersionInfo]::GetVersionInfo($env:LP_BRAND_FILE)
foreach ($field in $expected.strings.PSObject.Properties) {
  if ([string]$info.($field.Name) -cne [string]$field.Value) { throw "Native PE field mismatch: $($field.Name)" }
}
$fileVersion = "$($info.FileMajorPart).$($info.FileMinorPart).$($info.FileBuildPart).$($info.FilePrivatePart)"
$productVersion = "$($info.ProductMajorPart).$($info.ProductMinorPart).$($info.ProductBuildPart).$($info.ProductPrivatePart)"
if ($fileVersion -cne $expected.numericVersion -or $productVersion -cne $expected.numericVersion) { throw 'Native fixed version mismatch' }
Write-Host 'PASS: Windows FileVersionInfo reads approved candidate name, company, copyright and versions.'
