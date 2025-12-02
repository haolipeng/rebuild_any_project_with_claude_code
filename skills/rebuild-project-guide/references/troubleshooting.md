# 常见问题与解决方案

## 工具相关

### Q: rebuild 命令找不到

**症状**:
```
bash: rebuild: command not found
```

**解决方案**:
```bash
# 1. 检查是否已编译
ls ./rebuild

# 2. 如果不存在，编译工具
go build -o rebuild ./cmd/rebuild

# 3. 或者使用相对路径运行
./rebuild help
```

---

### Q: 编译失败，缺少依赖

**症状**:
```
cannot find package "github.com/..."
```

**解决方案**:
```bash
# 下载依赖
go mod tidy

# 重新编译
go build -o rebuild ./cmd/rebuild
```

---

## 项目分析

### Q: 分析远程项目失败

**症状**:
```
克隆失败: repository not found
```

**可能原因**:
1. URL 格式不正确
2. 仓库为私有
3. 网络问题

**解决方案**:
```bash
# 检查 URL 格式
rebuild analyze https://github.com/user/repo

# 私有仓库需要先配置认证
git config --global credential.helper store

# 网络问题可以先手动克隆
git clone https://github.com/user/repo /tmp/repo
rebuild analyze /tmp/repo
```

---

### Q: 不支持的编程语言

**症状**:
```
不支持的语言: xxx
```

**当前支持**:
- Go
- Python
- JavaScript/TypeScript
- Java
- Rust

**解决方案**:
对于不支持的语言，可以使用通用分析模式，但跨语言迁移功能受限。

---

## Demo 学习

### Q: Demo 前置条件未满足

**症状**:
```
未完成前置条件: linux-namespace
```

**解决方案**:
```bash
# 查看 Demo 依赖关系
rebuild demo list

# 先完成前置 Demo
rebuild demo start linux-namespace
```

---

### Q: Demo 代码无法运行

**可能原因**:
1. 缺少 root 权限（容器类 Demo）
2. 操作系统不支持（Linux 特有功能）
3. 依赖未安装

**解决方案**:

对于容器类 Demo：
```bash
# 需要 root 权限
sudo ./your-demo

# 或者使用 Docker 环境
docker run -it --privileged golang:latest bash
```

对于 macOS 用户：
- 容器相关 Demo 需要在 Linux 虚拟机中运行
- 可使用 Docker Desktop 或 Multipass

---

### Q: 进度丢失

**数据存储位置**: `~/.rebuild/`

**解决方案**:
```bash
# 查看进度文件
cat ~/.rebuild/progress.json

# 如果损坏，重置进度
rebuild demo status
```

---

## 项目生成

### Q: 模板不存在

**症状**:
```
模板不存在: xxx
```

**解决方案**:
```bash
# 查看可用模板
rebuild generate list

# 使用正确的模板 ID
rebuild generate mini-docker my-project
```

---

### Q: 生成目录权限问题

**解决方案**:
```bash
# 检查目录权限
ls -la ./

# 指定其他输出目录
rebuild generate mini-docker my-project /tmp/output
```

---

## 成就系统

### Q: 成就未解锁

成就需要完成特定条件才能解锁。常见问题：

1. **首次完成 Demo** - 需要完整完成，不是仅开始
2. **连续天数** - 需要每天至少完成一个操作
3. **隐藏成就** - 特定时间或条件触发

```bash
# 查看成就进度
rebuild achievement

# 查看详细统计
rebuild achievement stats
```

---

## 获取帮助

如果以上方案无法解决问题：

1. **查看帮助**:
   ```bash
   rebuild help
   rebuild <command> --help
   ```

2. **启动向导**:
   ```bash
   rebuild wizard
   ```

3. **查看版本**:
   ```bash
   rebuild version
   ```
