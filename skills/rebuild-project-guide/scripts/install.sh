#!/bin/bash
# Rebuild Project Guide - 安装脚本
# 用于将 skill 安装到 Claude Code 环境

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(dirname "$SCRIPT_DIR")"
SKILL_NAME="rebuild-project-guide"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_header() {
    echo -e "${BLUE}╭────────────────────────────────────╮${NC}"
    echo -e "${BLUE}│  Rebuild Project Guide Installer   │${NC}"
    echo -e "${BLUE}╰────────────────────────────────────╯${NC}"
    echo
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

# 安装到全局 skills 目录
install_global() {
    local target_dir="$HOME/.claude/skills/$SKILL_NAME"

    echo "安装到全局目录: $target_dir"

    mkdir -p "$HOME/.claude/skills"

    if [ -d "$target_dir" ]; then
        print_warning "已存在同名 skill，将被覆盖"
        rm -rf "$target_dir"
    fi

    cp -r "$SKILL_DIR" "$target_dir"
    print_success "Skill 已安装到全局目录"
}

# 安装到项目目录
install_project() {
    local project_dir="${1:-.}"
    local target_dir="$project_dir/.claude/skills/$SKILL_NAME"

    echo "安装到项目目录: $target_dir"

    mkdir -p "$project_dir/.claude/skills"

    if [ -d "$target_dir" ]; then
        print_warning "已存在同名 skill，将被覆盖"
        rm -rf "$target_dir"
    fi

    cp -r "$SKILL_DIR" "$target_dir"
    print_success "Skill 已安装到项目目录"
}

# 编译 CLI 工具
build_cli() {
    local project_root="$(dirname "$(dirname "$SKILL_DIR")")"

    echo "编译 CLI 工具..."

    if [ ! -f "$project_root/go.mod" ]; then
        print_error "找不到 go.mod，请确保在项目根目录运行"
        return 1
    fi

    cd "$project_root"
    go build -o rebuild ./cmd/rebuild

    if [ -f "$project_root/rebuild" ]; then
        print_success "CLI 工具编译成功: $project_root/rebuild"
    else
        print_error "编译失败"
        return 1
    fi
}

# 显示使用帮助
show_help() {
    echo "用法: $0 [选项]"
    echo
    echo "选项:"
    echo "  --global        安装到全局 ~/.claude/skills/"
    echo "  --project DIR   安装到指定项目目录"
    echo "  --build         编译 CLI 工具"
    echo "  --all           执行所有操作（全局安装 + 编译）"
    echo "  --help          显示此帮助信息"
    echo
    echo "示例:"
    echo "  $0 --global              # 全局安装"
    echo "  $0 --project ./myapp     # 安装到项目"
    echo "  $0 --all                 # 全局安装并编译 CLI"
}

# 主函数
main() {
    print_header

    if [ $# -eq 0 ]; then
        show_help
        exit 0
    fi

    while [ $# -gt 0 ]; do
        case "$1" in
            --global)
                install_global
                shift
                ;;
            --project)
                install_project "$2"
                shift 2
                ;;
            --build)
                build_cli
                shift
                ;;
            --all)
                install_global
                build_cli
                shift
                ;;
            --help)
                show_help
                exit 0
                ;;
            *)
                print_error "未知选项: $1"
                show_help
                exit 1
                ;;
        esac
    done

    echo
    print_success "安装完成！"
    echo
    echo "后续步骤:"
    echo "  1. 重启 Claude Code 以加载新 skill"
    echo "  2. 尝试说 \"我想学习 Docker 的实现原理\""
    echo
}

main "$@"
