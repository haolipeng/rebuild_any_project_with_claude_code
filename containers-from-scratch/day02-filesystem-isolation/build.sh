#!/bin/bash
set -e

echo "========================================="
echo "  编译 Day 2: 文件系统隔离"
echo "========================================="
echo ""

# 下载依赖
echo "[1/2] 下载依赖..."
go mod download

# 编译
echo "[2/2] 编译..."
go build -o gocker .

echo ""
echo "✅ 编译成功！"
echo ""
echo "可执行文件: ./gocker"
echo ""
echo "快速开始:"
echo "  sudo ./gocker run /path/to/alpine-rootfs /bin/sh"
echo ""
