#!/bin/bash
set -e

echo "========================================="
echo "  Day 1: 进程隔离 - 测试"
echo "========================================="
echo ""

# 检查是否编译了
if [ ! -f "./gocker" ]; then
    echo "❌ 找不到 gocker 可执行文件"
    echo "请先运行: bash build.sh"
    exit 1
fi

# 检查 root 权限
if [ "$EUID" -ne 0 ]; then
    echo "❌ 请使用 root 权限运行测试"
    echo "使用: sudo bash test.sh"
    exit 1
fi

# 检查 rootfs
ROOTFS="../resources/alpine-rootfs"
if [ ! -d "$ROOTFS/bin" ]; then
    echo "❌ 找不到 Alpine rootfs"
    echo "请先运行: cd ../resources && bash scripts/prepare-rootfs.sh"
    exit 1
fi

echo "✅ 环境检查通过"
echo ""

# 测试 1: 简单命令
echo "=== 测试 1: 运行简单命令 ==="
echo "执行: echo 'Hello from container'"
./gocker run "$ROOTFS" /bin/echo "Hello from container"
echo ""

# 测试 2: 查看 PID
echo "=== 测试 2: 验证 PID Namespace ==="
echo "容器内的进程树应该只显示容器内的进程"
echo "提示：在容器内执行 'ps aux' 查看进程"
echo "按 Ctrl+D 退出容器"
echo ""
./gocker run "$ROOTFS" /bin/sh -c "ps aux 2>/dev/null || ps"
echo ""

# 测试 3: 交互式 shell
echo "=== 测试 3: 交互式 shell ==="
echo "即将进入容器 shell"
echo "尝试运行以下命令来验证隔离："
echo "  - ps aux      (查看进程，应该只有少量进程)"
echo "  - echo \$\$     (查看当前 shell 的 PID)"
echo "  - ls /proc    (查看 proc 文件系统)"
echo "按 Ctrl+D 或输入 exit 退出"
echo ""
./gocker run "$ROOTFS" /bin/sh

echo ""
echo "========================================="
echo "✅ 所有测试完成"
echo "========================================="
echo ""
echo "Day 1 核心概念回顾:"
echo "  - PID Namespace: 进程隔离"
echo "  - Mount Namespace: 挂载点隔离"
echo ""
echo "下一步: Day 2 - 文件系统隔离 (Chroot + UTS)"
