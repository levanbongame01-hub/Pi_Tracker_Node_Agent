$ErrorActionPreference = "Stop"

$projectRoot = Split-Path -Parent $PSScriptRoot
Push-Location $projectRoot

$projectName = "pna-volume-test-" + [Guid]::NewGuid().ToString("N").Substring(0, 10)
$containerName = "$projectName-agent"
$imageName = "$($projectName):test"
$dataVolume = "$projectName-data"
$keysVolume = "$projectName-keys"

$environmentNames = @(
    "PI_AGENT_DATA_VOLUME",
    "PI_AGENT_KEYS_VOLUME",
    "PI_AGENT_CONTAINER_NAME",
    "PI_AGENT_IMAGE"
)
$previousEnvironment = @{}
foreach ($name in $environmentNames) {
    $previousEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, "Process")
}

$env:PI_AGENT_DATA_VOLUME = $dataVolume
$env:PI_AGENT_KEYS_VOLUME = $keysVolume
$env:PI_AGENT_CONTAINER_NAME = $containerName
$env:PI_AGENT_IMAGE = $imageName

function Invoke-Compose {
    param([string[]]$Arguments)
    & docker compose --project-name $projectName --file compose.yaml @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "docker compose failed: $($Arguments -join ' ')"
    }
}

function Get-IdentityLines {
    $output = @(& docker logs --tail 200 $containerName 2>$null)
    if ($LASTEXITCODE -ne 0) {
        return @()
    }
    return @($output | Where-Object { $_ -match '"msg":"agent_identity_ready"' })
}

function Wait-ForIdentity {
    param([int]$PreviousCount = 0)
    for ($attempt = 0; $attempt -lt 30; $attempt++) {
        $lines = @(Get-IdentityLines)
        if ($lines.Count -gt $PreviousCount) {
            $entry = $lines[-1] | ConvertFrom-Json
            return ("{0}{1}{2}" -f $entry.agent_id, [char]9, $entry.public_key_sha256)
        }
        Start-Sleep -Seconds 1
    }

    Write-Host "Container state:"
    & docker inspect --format '{{.State.Status}} exit={{.State.ExitCode}} error={{.State.Error}}' $containerName
    Write-Host "Container logs:"
    & docker logs $containerName
    throw "Timed out waiting for Agent identity initialization."
}

function Assert-SameIdentity {
    param(
        [string]$Expected,
        [string]$Actual,
        [string]$Stage
    )
    if ($Actual -cne $Expected) {
        throw "Agent identity changed during $Stage. Expected '$Expected'; got '$Actual'."
    }
    Write-Host "PASS: Agent ID and Public Key fingerprint survived $Stage."
}

try {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw "Docker CLI was not found. Install/start Docker Desktop, then retry."
    }
    & docker info *> $null
    if ($LASTEXITCODE -ne 0) {
        throw "Docker Desktop is not running or the Docker Engine is unavailable."
    }

    Write-Host "1/5: First start creates identity in two separate named volumes."
    Invoke-Compose -Arguments @("up", "-d", "--build")
    $firstIdentity = Wait-ForIdentity
    if ($firstIdentity -notmatch '^[0-9a-f]{64}\t[0-9a-f]{64}$') {
        throw "Unexpected Agent identity log fields: $firstIdentity"
    }

    $mounts = & docker inspect --format '{{range .Mounts}}{{println .Name .Destination}}{{end}}' $containerName
    if ($LASTEXITCODE -ne 0 -or $mounts -notmatch [regex]::Escape("$dataVolume /var/lib/pi-node-agent/data") -or $mounts -notmatch [regex]::Escape("$keysVolume /var/lib/pi-node-agent/keys")) {
        throw "Container does not have the expected separate data and key volume mounts."
    }
    Write-Host "PASS: Separate data and key volumes are mounted at the expected paths."

    Write-Host "2/5: Restarting the same container."
    $beforeCount = @(Get-IdentityLines).Count
    Invoke-Compose -Arguments @("restart", "pi-node-agent")
    $afterRestart = Wait-ForIdentity -PreviousCount $beforeCount
    Assert-SameIdentity $firstIdentity $afterRestart "container restart"

    Write-Host "3/5: Recreating the container."
    Invoke-Compose -Arguments @("up", "-d", "--force-recreate")
    $afterRecreate = Wait-ForIdentity
    Assert-SameIdentity $firstIdentity $afterRecreate "container recreation"

    Write-Host "4/5: Compose down/up without -v."
    Invoke-Compose -Arguments @("down")
    & docker volume inspect $dataVolume *> $null
    if ($LASTEXITCODE -ne 0) { throw "Agent data volume was unexpectedly removed by compose down." }
    & docker volume inspect $keysVolume *> $null
    if ($LASTEXITCODE -ne 0) { throw "Agent key volume was unexpectedly removed by compose down." }
    Invoke-Compose -Arguments @("up", "-d")
    $afterDownUp = Wait-ForIdentity
    Assert-SameIdentity $firstIdentity $afterDownUp "Compose down/up without volume deletion"

    Write-Host "5/5: Removing only the test key volume must fail closed."
    Invoke-Compose -Arguments @("down")
    & docker volume rm $keysVolume
    if ($LASTEXITCODE -ne 0) { throw "Could not remove the isolated test key volume." }

    $failureLog = Join-Path ([IO.Path]::GetTempPath()) "$projectName-key-loss.log"
    try {
        $runArguments = @(
            "run", "--rm", "--read-only", "--user", "65532:65532",
            "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
            "--pids-limit", "128",
            "--volume", "$($dataVolume):/var/lib/pi-node-agent/data",
            "--volume", "$($keysVolume):/var/lib/pi-node-agent/keys",
            $imageName
        )
        & docker @runArguments *> $failureLog
        $runExitCode = $LASTEXITCODE
        if ($runExitCode -eq 0) {
            throw "Agent unexpectedly started after its wrapping-key volume was removed."
        }
        $failureOutput = Get-Content -Raw $failureLog
        if ($failureOutput -notmatch "encrypted record authentication failed") {
            throw "Agent failed for an unexpected reason after key-volume loss: $failureOutput"
        }
        if ($failureOutput -match '"msg":"agent_identity_ready"') {
            throw "Agent announced a ready identity after key-volume loss."
        }
    }
    finally {
        Remove-Item -LiteralPath $failureLog -Force -ErrorAction SilentlyContinue
    }

    Write-Host "PASS: Missing wrapping key causes startup failure; no replacement identity is announced."
    Write-Host "All Docker named-volume persistence checks passed."
}
finally {
    try {
        Invoke-Compose -Arguments @("down", "--volumes", "--remove-orphans")
    }
    catch {
        Write-Warning "Test cleanup reported an error: $($_.Exception.Message)"
    }

    foreach ($name in $environmentNames) {
        [Environment]::SetEnvironmentVariable($name, $previousEnvironment[$name], "Process")
    }
    Pop-Location
}
