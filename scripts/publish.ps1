# Run inside the extracted source tree in Windows PowerShell 5.1.
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
function Invoke-ProjectGit {
    & git @args
    if ($LASTEXITCODE -ne 0) { throw "Git command failed. No force push was attempted." }
}
$url = 'https://github.com/Bneoxy/AutoDeploy.git'
if (-not (Test-Path .git)) {
    Invoke-ProjectGit init -b main
    Invoke-ProjectGit remote add origin $url
}
if ((Invoke-ProjectGit remote get-url origin) -ne $url) { throw 'Unexpected origin.' }
if ((Invoke-ProjectGit branch --show-current) -ne 'main') { throw 'Expected main.' }
Invoke-ProjectGit add -- VERSION .gitattributes .gitignore .github cmd internal deploy docs example scripts vendor go.mod go.sum README.md install.sh
Invoke-ProjectGit update-index --chmod=+x install.sh scripts/install.sh scripts/uninstall.sh scripts/build.sh scripts/package.sh
git diff --cached --quiet
if ($LASTEXITCODE -eq 1) { Invoke-ProjectGit commit -m 'Build AutoDeploy CLI, Linux installer, release workflow and operator guides' }
elseif ($LASTEXITCODE -ne 0) { throw 'Cannot inspect staged files.' }
Invoke-ProjectGit push -u origin main
Write-Host 'Check https://github.com/Bneoxy/AutoDeploy/actions for the release result.'
