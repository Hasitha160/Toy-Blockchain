Write-Host "==========================================" -ForegroundColor Cyan
Write-Host " Starting Toy Blockchain 3-Node Cluster " -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan

# 1. Start Node 1 on Port 8001
Write-Host "[1/3] Launching Node 1 on port 8001..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "go run main.go -port 8001 -peers localhost:8002,localhost:8003"

Start-Sleep -Seconds 2

# 2. Start Node 2 on Port 8002
Write-Host "[2/3] Launching Node 2 on port 8002..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "go run main.go -port 8002 -peers localhost:8001,localhost:8003"

Start-Sleep -Seconds 2

# 3. Start Node 3 on Port 8003
Write-Host "[3/3] Launching Node 3 on port 8003..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "go run main.go -port 8003 -peers localhost:8001,localhost:8002"

Write-Host "`nAll 3 nodes launched successfully in separate windows!" -ForegroundColor Green
Write-Host "Peers connected in full mesh: 8001 <-> 8002 <-> 8003" -ForegroundColor Green