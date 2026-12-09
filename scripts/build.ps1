# Fox-Panel 本机快速构建（Windows / PowerShell 5.1+）
# 产出：out\fox-panel（linux/amd64 静态二进制，约 23MB）
# 用法：powershell -ExecutionPolicy Bypass -File scripts\build.ps1

param(
  [string]$Version = "2.45",
  [string]$NpmRegistry = "https://registry.npmmirror.com",
  [string]$GoProxy = "https://goproxy.cn,direct"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

Write-Host "[1/4] 安装前端依赖..." -ForegroundColor Cyan
if (-not (Test-Path "node_modules")) {
  npm ci --no-audit --no-fund --registry=$NpmRegistry
} else {
  Write-Host "      node_modules 已存在，跳过"
}

Write-Host "[2/4] 构建前端..." -ForegroundColor Cyan
if (Test-Path "dist") { [System.IO.Directory]::Delete((Join-Path $root "dist"), $true) }
npm run build-only
if (-not (Test-Path "dist\index.html")) { throw "前端构建失败：dist\index.html 不存在" }

Write-Host "[3/4] 交叉编译 linux/amd64..." -ForegroundColor Cyan
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
  throw "未找到 go 命令。请安装 Go 1.22+ 或使用 Dockerfile 多阶段构建。"
}
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:GOPROXY = $GoProxy
New-Item -ItemType Directory -Force -Path "out" | Out-Null
go build -trimpath -o "out\fox-panel" `
  -ldflags="-s -w -X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=docker" `
  ./main.go

Write-Host "[4/4] 完成" -ForegroundColor Green
Get-Item "out\fox-panel" | Select-Object Name, @{n="SizeMB";e={[math]::Round($_.Length/1MB,1)}}
Write-Host "下一步：docker build -t fox-panel:$Version ."
