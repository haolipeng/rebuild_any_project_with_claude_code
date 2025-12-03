#!/bin/bash
set -e

echo "========================================="
echo "  Day 2: 文件系统隔离 - 测试"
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

# 测试 3: 验证主机名隔离
echo "=== 测试 3: 验证 UTS Namespace (主机名) ==="
echo "容器内的主机名应该是 'container'"
./gocker run "$ROOTFS" /bin/sh -c "hostname"
echo ""

# 测试 4: 验证文件系统隔离
echo "=== 测试 4: 验证 Chroot (文件系统隔离) ==="
echo "容器内应该只能看到 Alpine rootfs 的内容"
./gocker run "$ROOTFS" /bin/sh -c "ls / && echo '---' && cat /etc/os-release | head -3"
echo ""

# 测试 5: 交互式 shell
echo "=== 测试 5: 交互式 shell ==="
echo "即将进入容器 shell"
echo "尝试运行以下命令来验证隔离："
echo "  - hostname    (应该显示 'container')"
echo "  - ps aux      (只能看到容器内的进程)"
echo "  - ls /        (只能看到 Alpine rootfs 的内容)"
echo "  - cat /etc/os-release (查看 OS 信息)"
echo "按 Ctrl+D 或输入 exit 退出"
echo ""
./gocker run "$ROOTFS" /bin/sh

echo ""
echo "========================================="
echo "✅ 所有测试完成"
echo "========================================="
echo ""
echo "Day 2 核心概念回顾:"
echo "  - Chroot: 文件系统隔离"
echo "  - UTS Namespace: 主机名隔离"
echo "  - /proc 挂载: 进程信息可见性"
echo ""
echo "下一步: Day 3 - OverlayFS (分层存储)"
