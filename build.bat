@echo off
REM CloudSX 构建脚本 - 前端编译 + Go编译（静态文件嵌入二进制）

cd /d "%~dp0"

echo === 1. 编译前端 ===
cd frontend
if not exist "node_modules" (
    echo 安装前端依赖...
    call npm install
)
call npm run build
cd ..

echo === 2. 复制静态文件 ===
if exist "web" rmdir /s /q web
xcopy /e /i /q "frontend\dist" "web"

echo === 3. 清理前端构建产物 ===
if exist "frontend\dist" rmdir /s /q frontend\dist

echo === 4. 编译 Go 二进制 ===
go build -o cloudsx.exe .
echo === 构建完成 ===
dir /b cloudsx.exe 2>nul
