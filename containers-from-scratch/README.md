# 从零实现容器系统 - 11天实战教程

> 通过增量式开发，深入理解 Docker 容器的底层原理

## 📚 项目简介

本项目通过 **11天的增量式开发**，带你从零实现一个类似 Docker 的容器运行时。每天约100行代码，循序渐进地构建完整的容器系统。

### 你将学到

- 🔧 Linux Namespaces（进程隔离的核心）
- 📦 OverlayFS（镜像分层存储）
- 🚦 Cgroups（资源限制机制）
- 🌐 容器网络（Bridge、Veth Pair、NAT）
- 🐳 Docker 镜像管理（拉取、存储、使用）
- 🔍 容器生命周期管理（创建、执行、查询）

### 项目特点

- ✅ **增量构建**：每天基于前一天的代码逐步演进
- ✅ **代码量适中**：每天约100行代码，便于理解和消化
- ✅ **可运行验证**：每天的代码都能独立编译运行
- ✅ **详细文档**：每天≥800字的教程，配有示例和练习

## 🗓️ 11天学习路线

| Day | 主题 | 核心内容 | 代码量 |
|-----|------|---------|--------|
| **1** | [进程隔离](./day01-hello-container/) | PID + Mount Namespace | ~80行 |
| **2** | [文件系统隔离](./day02-filesystem-isolation/) | Chroot + UTS Namespace | ~90行 |
| **3** | [OverlayFS](./day03-overlayfs/) | 镜像分层、写时复制 | ~85行 |
| **4** | [Cgroups 内存](./day04-cgroups-memory/) | 内存限制、OOM Killer | ~95行 |
| **5** | [Cgroups 进阶](./day05-cgroups-advanced/) | CPU + PIDs 限制 | ~90行 |
| **6** | [网络基础](./day06-networking-basics/) | Bridge + Network NS | ~100行 |
| **7** | [网络互联](./day07-networking-veth/) | Veth Pair + 容器通信 | ~105行 |
| **8** | [镜像管理1](./day08-image-management-1/) | 本地镜像数据库 | ~110行 |
| **9** | [镜像管理2](./day09-image-management-2/) | Docker Hub 集成 | ~120行 |
| **10** | [容器管理](./day10-container-management/) | PS + Exec 命令 | ~115行 |
| **11** | [互联网访问](./day11-internet-access/) | NAT + 路由配置 | ~85行 |

**总计：约 1075 行代码，平均每天 98 行**

## 🚀 快速开始

### 环境要求

- **操作系统**：Linux（推荐 Ubuntu 22.04）
- **Go 版本**：1.14 或更高
- **权限**：需要 root 权限（涉及系统调用）
- **内核**：Linux 4.0+（支持 Namespaces）

详细环境准备请查看 [docs/prerequisites.md](./docs/prerequisites.md)

### 学习方式

```bash
# 1. 克隆本项目
git clone <your-repo-url> containers-from-scratch
cd containers-from-scratch

# 2. 从 Day 1 开始
cd day01-hello-container
cat README.md  # 阅读当天教程

# 3. 编写代码（参考教程）
# 可以参考 Gocker 源码，但建议亲手实现

# 4. 编译运行
go build -o gocker .
sudo ./gocker run /path/to/alpine-rootfs /bin/sh

# 5. 完成练习题
# 每天的 README 末尾都有练习题

# 6. 进入下一天
cd ../day02-filesystem-isolation
```

## 📖 学习建议

### 对于初学者

1. **按顺序学习**：不要跳跃，每天的内容都有依赖关系
2. **动手实践**：不要只看代码，一定要亲手实现
3. **理解原理**：重点理解 Linux 系统调用的作用
4. **做好笔记**：记录遇到的问题和解决方法
5. **完成练习**：每天的练习题能巩固理解

### 对于有经验者

1. 可以适当加快节奏，但建议仍然按顺序进行
2. 思考如何优化和扩展功能
3. 对比 Docker 源码，理解工业级实现的差异
4. 尝试完成扩展挑战（Day 12-14）

## 🎯 学习成果

完成本教程后，你将能够：

- ✅ 清楚地解释容器的本质
- ✅ 从零实现一个基础的容器运行时
- ✅ 理解 Docker 的核心工作原理
- ✅ 掌握 Linux 系统编程的关键技术
- ✅ 具备阅读 Docker/containerd 源码的能力

## 📂 项目结构

```
containers-from-scratch/
├── README.md                      # 本文件
├── docs/                          # 文档目录
│   ├── prerequisites.md           # 环境准备
│   ├── concepts.md                # 核心概念速查
│   └── faq.md                     # 常见问题
├── day01-hello-container/         # Day 1 教程和代码
│   ├── README.md                  # 当天详细教程
│   ├── main.go
│   ├── container.go
│   └── ...
├── day02-filesystem-isolation/
├── ...
├── day11-internet-access/
└── resources/                     # 公共资源
    ├── alpine-rootfs/             # Alpine Linux rootfs
    └── scripts/
        └── prepare-rootfs.sh      # rootfs 准备脚本
```

## 🔧 技术栈

- **编程语言**：Go 1.14+
- **核心技术**：
  - Linux Namespaces (PID, Mount, UTS, IPC, Network)
  - Linux Cgroups (CPU, Memory, PIDs)
  - OverlayFS
  - Linux Networking (Bridge, Veth Pair, iptables)
- **第三方库**：
  - `golang.org/x/sys/unix` - Unix 系统调用
  - `github.com/vishvananda/netlink` - 网络配置
  - `github.com/google/go-containerregistry` - 镜像管理

## 📚 参考资料

### 核心参考

- [Gocker 项目](https://github.com/shuveb/containers-the-hard-way) - 本项目的参考实现
- [Gocker 博客文章](https://unixism.net/2020/06/containers-the-hard-way-gocker-a-mini-docker-written-in-go/)
- [GeeCache](https://geektutu.com/post/geecache.html) - 教学风格参考

### Linux 文档

- [namespaces(7)](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [cgroups(7)](https://man7.org/linux/man-pages/man7/cgroups.7.html)
- [mount(8)](https://man7.org/linux/man-pages/man8/mount.8.html)
- [OverlayFS 文档](https://www.kernel.org/doc/html/latest/filesystems/overlayfs.html)

### 扩展阅读

- [OCI 规范](https://github.com/opencontainers/image-spec)
- [Docker 官方文档](https://docs.docker.com/)
- [容器技术原理](https://www.ianlewis.org/en/how-do-containers-work)

## 🤝 贡献指南

欢迎贡献！你可以：

- 🐛 报告 Bug
- 💡 提出改进建议
- 📝 完善文档
- 🎨 改进代码示例
- 🌟 Star 本项目

## ⚠️ 注意事项

1. **Root 权限**：本项目需要 root 权限运行，建议在虚拟机中学习
2. **生产环境**：这是教学项目，不要用于生产环境
3. **安全性**：代码未经充分的安全审计，仅用于学习
4. **资源占用**：容器会占用系统资源，注意合理分配

## 📄 许可证

MIT License

## 🙏 致谢

- [Gocker](https://github.com/shuveb/containers-the-hard-way) 项目及其作者
- Linux 社区的优秀文档
- 所有为容器技术做出贡献的开发者

---

**开始你的容器之旅吧！** 🚀

从 [Day 1: 进程隔离](./day01-hello-container/README.md) 开始
