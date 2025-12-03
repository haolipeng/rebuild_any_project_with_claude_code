# 环境准备指南

本文档帮助你准备学习环境，确保能够顺利进行 11 天的容器实战学习。

## 操作系统要求

### 推荐配置

- **操作系统**：Ubuntu 22.04 LTS（或其他 Linux 发行版）
- **内核版本**：4.0 或更高（支持完整的 Namespace 特性）
- **内存**：至少 2GB
- **磁盘空间**：至少 10GB（用于镜像存储）

### 检查内核版本

```bash
uname -r
# 输出示例：5.15.0-56-generic
```

如果版本低于 4.0，建议升级内核或使用虚拟机。

### 为什么建议使用虚拟机？

本项目需要 **root 权限**，会对系统进行以下操作：

- 创建网络设备（gocker0 网桥）
- 修改 iptables 规则
- 创建 cgroups
- 挂载文件系统

**强烈建议**在虚拟机中学习，避免影响主机系统。

## Go 环境安装

### 安装 Go

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install golang-go

# 检查版本
go version
# 输出示例：go version go1.18.1 linux/amd64
```

或者从官网下载最新版本：https://go.dev/dl/

### 配置 Go 环境

```bash
# 设置 GOPATH（可选）
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin

# 启用 Go Modules
export GO111MODULE=on

# 配置国内代理（可选，加速依赖下载）
go env -w GOPROXY=https://goproxy.cn,direct
```

### 验证 Go 安装

```bash
go version
go env
```

## 系统依赖安装

### Ubuntu/Debian

```bash
sudo apt update
sudo apt install -y \
    build-essential \
    git \
    iptables \
    wget \
    curl \
    net-tools
```

### CentOS/RHEL

```bash
sudo yum install -y \
    gcc \
    git \
    iptables \
    wget \
    curl \
    net-tools
```

## Root 权限配置

### 获取 Root 权限

本项目的所有容器操作都需要 root 权限。

**方式 1：使用 sudo**

```bash
sudo ./gocker run alpine /bin/sh
```

**方式 2：切换到 root 用户**

```bash
sudo su -
cd /path/to/containers-from-scratch
```

### 为什么需要 Root？

容器技术涉及以下需要 root 权限的操作：

- **Namespace 创建**：`CLONE_NEWPID`, `CLONE_NEWNET` 等
- **Chroot**：隔离文件系统
- **Mount 操作**：挂载 proc, tmpfs, overlay
- **网络配置**：创建 bridge, veth pair
- **iptables 规则**：配置 NAT
- **Cgroups 管理**：写入 `/sys/fs/cgroup/`

## 准备测试镜像

### 下载 Alpine Linux Rootfs

Alpine Linux 是一个轻量级的 Linux 发行版，非常适合作为容器测试镜像。

```bash
cd containers-from-scratch/resources

# 下载 Alpine minirootfs（约 3MB）
wget https://dl-cdn.alpinelinux.org/alpine/v3.18/releases/x86_64/alpine-minirootfs-3.18.0-x86_64.tar.gz

# 解压到 alpine-rootfs 目录
mkdir -p alpine-rootfs
tar -xzf alpine-minirootfs-3.18.0-x86_64.tar.gz -C alpine-rootfs

# 验证
ls alpine-rootfs/
# 应该看到：bin dev etc home lib media mnt opt proc root run sbin srv sys tmp usr var
```

### 准备脚本

创建 `resources/scripts/prepare-rootfs.sh`：

```bash
#!/bin/bash
set -e

echo "准备 Alpine Linux rootfs..."

cd "$(dirname "$0")/../"

# 检查是否已存在
if [ -d "alpine-rootfs/bin" ]; then
    echo "✓ rootfs 已存在"
    exit 0
fi

# 下载
echo "下载 Alpine minirootfs..."
ALPINE_VERSION="3.18.0"
wget -O alpine.tar.gz \
    "https://dl-cdn.alpinelinux.org/alpine/v3.18/releases/x86_64/alpine-minirootfs-${ALPINE_VERSION}-x86_64.tar.gz"

# 解压
echo "解压中..."
mkdir -p alpine-rootfs
tar -xzf alpine.tar.gz -C alpine-rootfs

# 清理
rm alpine.tar.gz

echo "✓ rootfs 准备完成"
ls alpine-rootfs/
```

## 验证环境

运行以下检查脚本，确保环境准备就绪：

```bash
#!/bin/bash
set -e

echo "=== 环境检查 ==="

# 检查 Go
echo -n "Go 版本: "
go version || echo "❌ Go 未安装"

# 检查内核版本
echo -n "内核版本: "
uname -r
KERNEL_VERSION=$(uname -r | cut -d. -f1)
if [ "$KERNEL_VERSION" -lt 4 ]; then
    echo "❌ 内核版本过低（需要 >= 4.0）"
else
    echo "✓ 内核版本符合要求"
fi

# 检查 root 权限
if [ "$EUID" -ne 0 ]; then
    echo "❌ 请使用 root 权限运行"
else
    echo "✓ 已获得 root 权限"
fi

# 检查必需命令
for cmd in git iptables wget; do
    if command -v $cmd &> /dev/null; then
        echo "✓ $cmd 已安装"
    else
        echo "❌ $cmd 未安装"
    fi
done

# 检查 rootfs
if [ -d "resources/alpine-rootfs/bin" ]; then
    echo "✓ Alpine rootfs 已准备"
else
    echo "⚠️  Alpine rootfs 未准备，请运行："
    echo "   bash resources/scripts/prepare-rootfs.sh"
fi

echo ""
echo "=== 检查完成 ==="
```

将上述脚本保存为 `check-env.sh` 并运行：

```bash
chmod +x check-env.sh
sudo ./check-env.sh
```

## 常见问题

### Q1: 在 macOS 或 Windows 上能学习吗？

**A:** 不能直接学习。容器技术深度依赖 Linux 内核特性。

**解决方案**：
- 使用 VirtualBox 或 VMware 安装 Ubuntu 虚拟机
- 使用 Docker Desktop 内置的 Linux 虚拟机（不推荐）
- 使用 WSL2（Windows Subsystem for Linux 2）

### Q2: 为什么需要 root 权限？

**A:** 容器涉及的系统调用（Namespace、Mount、网络配置等）都需要 root 权限。这是 Linux 内核的安全限制。

### Q3: 可以在云服务器上学习吗？

**A:** 可以，但需要注意：
- 确保有 root 权限
- 确保内核版本符合要求
- 小心网络配置，避免影响 SSH 连接
- 建议使用快照备份

### Q4: Go 版本必须是 1.14 吗？

**A:** 不是。1.14 是最低要求，建议使用更新的版本（如 1.18+）。更新的版本性能更好，特性更丰富。

### Q5: 如何在虚拟机中访问容器？

**A:** 容器的网络是虚拟机内部的，外部无法直接访问。如果需要访问容器服务，可以：
- 在虚拟机内测试
- 配置端口转发（Day 11 之后的扩展内容）

## 推荐开发环境

### 编辑器

- **VSCode** + Go 插件（推荐）
- **GoLand**（JetBrains 出品）
- **Vim** + vim-go 插件

### 终端工具

- **tmux** - 终端复用器（方便同时查看容器内外）
- **htop** - 进程监控
- **iftop** - 网络流量监控

```bash
# 安装推荐工具
sudo apt install -y tmux htop iftop tcpdump
```

### 学习辅助工具

```bash
# 查看进程树
sudo apt install psmisc
pstree -p

# 查看 namespace
lsns

# 查看 cgroup
systemd-cgls
```

## 下一步

环境准备完成后，可以：

1. 阅读 [核心概念速查](./concepts.md)，了解基础知识
2. 从 [Day 1: 进程隔离](../day01-hello-container/README.md) 开始学习

---

**祝学习愉快！** 🚀
