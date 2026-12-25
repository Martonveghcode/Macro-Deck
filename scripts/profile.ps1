. "$PSScriptRoot\tools.ps1"
Push-Location $Root
try {
    New-Item -ItemType Directory -Force -Path 'work','benchmarks/raw-v2' | Out-Null
    $go = Find-DeckGo
    & $go test -run '^$' -bench '^BenchmarkDispatch$' -benchtime=6s -cpuprofile work/cpu.pprof -memprofile work/heap.pprof -o work/server.test.exe ./internal/server | Tee-Object -FilePath 'benchmarks/raw-v2/profile.txt'
    if ($LASTEXITCODE -ne 0) { throw 'Profiling failed' }
    foreach ($name in 'cpu','heap') {
        & $go tool pprof -top -nodecount=15 'work/server.test.exe' "work/$name.pprof" | Set-Content -Encoding utf8 -Path "benchmarks/raw-v2/$name-top.txt"
        if ($LASTEXITCODE -ne 0) { throw 'Profile summary failed' }
    }
} finally { Pop-Location }
