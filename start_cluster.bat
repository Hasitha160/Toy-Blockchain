@echo off
echo Starting 3 Blockchain Nodes...
start "Node 1 - Port 8001" powershell -NoExit -Command "go run main.go -port 8001 -peers localhost:8002,localhost:8003"
timeout /t 2 /nobreak >nul
start "Node 2 - Port 8002" powershell -NoExit -Command "go run main.go -port 8002 -peers localhost:8001,localhost:8003"
timeout /t 2 /nobreak >nul
start "Node 3 - Port 8003" powershell -NoExit -Command "go run main.go -port 8003 -peers localhost:8001,localhost:8002"
echo Cluster started.