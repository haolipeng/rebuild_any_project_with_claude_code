#!/bin/bash
set -e

echo "========================================="
echo "  准备 Alpine Linux Rootfs"
echo "========================================="
echo ""

cd "$(dirname "$0")/../"

ALPINE_VERSION="3.18.0"
ALPINE_ARCH="x86_64"
ALPINE_TAR="alpine-minirootfs-${ALPINE_VERSION}-${ALPINE_ARCH}.tar.gz"
DOWNLOAD_URL="https://dl-cdn.alpinelinux.org/alpine/v3.18/releases/${ALPINE_ARCH}/${ALPINE_TAR}"
ROOTFS_DIR="alpine-rootfs"

# 检查是否已存在
if [ -d "${ROOTFS_DIR}/bin" ]; then
    echo "✅ Alpine rootfs 已存在"
    echo "位置: $(pwd)/${ROOTFS_DIR}"
    echo ""
    ls -lh ${ROOTFS_DIR}/ | head -5
    echo "..."
    exit 0
fi

echo "[1/3] 下载 Alpine minirootfs (约 3MB)..."
echo "URL: ${DOWNLOAD_URL}"
if [ -f "${ALPINE_TAR}" ]; then
    echo "文件已存在，跳过下载"
else
    wget -O "${ALPINE_TAR}" "${DOWNLOAD_URL}"
    echo "✅ 下载完成"
fi
echo ""

echo "[2/3] 解压中..."
mkdir -p ${ROOTFS_DIR}
tar -xzf ${ALPINE_TAR} -C ${ROOTFS_DIR}
echo "✅ 解压完成"
echo ""

echo "[3/3] 清理临时文件..."
rm -f ${ALPINE_TAR}
echo "✅ 清理完成"
echo ""

echo "========================================="
echo "✅ Alpine rootfs 准备完成"
echo "========================================="
echo ""
echo "位置: $(pwd)/${ROOTFS_DIR}"
echo "大小: $(du -sh ${ROOTFS_DIR} | cut -f1)"
echo ""
echo "内容预览:"
ls -lh ${ROOTFS_DIR}/
echo ""
echo "快速测试:"
echo "  cd ../../day01-hello-container"
echo "  sudo ./gocker run ../resources/alpine-rootfs /bin/sh"
echo ""
