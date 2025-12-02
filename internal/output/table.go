package output

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Table 表格
type Table struct {
	Headers     []string
	Rows        [][]string
	MaxWidths   []int
	BorderStyle BorderStyle
	HeaderColor string
	RowColors   []string // 交替行颜色
	Padding     int
}

// BorderStyle 边框样式
type BorderStyle struct {
	TopLeft     string
	TopRight    string
	BottomLeft  string
	BottomRight string
	Horizontal  string
	Vertical    string
	TopT        string
	BottomT     string
	LeftT       string
	RightT      string
	Cross       string
}

// 预定义边框样式
var (
	BorderRounded = BorderStyle{
		TopLeft: "╭", TopRight: "╮", BottomLeft: "╰", BottomRight: "╯",
		Horizontal: "─", Vertical: "│",
		TopT: "┬", BottomT: "┴", LeftT: "├", RightT: "┤", Cross: "┼",
	}

	BorderSquare = BorderStyle{
		TopLeft: "┌", TopRight: "┐", BottomLeft: "└", BottomRight: "┘",
		Horizontal: "─", Vertical: "│",
		TopT: "┬", BottomT: "┴", LeftT: "├", RightT: "┤", Cross: "┼",
	}

	BorderDouble = BorderStyle{
		TopLeft: "╔", TopRight: "╗", BottomLeft: "╚", BottomRight: "╝",
		Horizontal: "═", Vertical: "║",
		TopT: "╦", BottomT: "╩", LeftT: "╠", RightT: "╣", Cross: "╬",
	}

	BorderSimple = BorderStyle{
		TopLeft: "+", TopRight: "+", BottomLeft: "+", BottomRight: "+",
		Horizontal: "-", Vertical: "|",
		TopT: "+", BottomT: "+", LeftT: "+", RightT: "+", Cross: "+",
	}

	BorderNone = BorderStyle{
		TopLeft: " ", TopRight: " ", BottomLeft: " ", BottomRight: " ",
		Horizontal: " ", Vertical: " ",
		TopT: " ", BottomT: " ", LeftT: " ", RightT: " ", Cross: " ",
	}
)

// NewTable 创建表格
func NewTable(headers ...string) *Table {
	return &Table{
		Headers:     headers,
		Rows:        make([][]string, 0),
		MaxWidths:   make([]int, len(headers)),
		BorderStyle: BorderRounded,
		HeaderColor: BrightCyan,
		RowColors:   []string{"", Dim},
		Padding:     1,
	}
}

// AddRow 添加行
func (t *Table) AddRow(cells ...string) *Table {
	// 确保行长度与表头一致
	row := make([]string, len(t.Headers))
	for i := range row {
		if i < len(cells) {
			row[i] = cells[i]
		}
	}
	t.Rows = append(t.Rows, row)
	return t
}

// SetBorder 设置边框样式
func (t *Table) SetBorder(style BorderStyle) *Table {
	t.BorderStyle = style
	return t
}

// SetHeaderColor 设置表头颜色
func (t *Table) SetHeaderColor(color string) *Table {
	t.HeaderColor = color
	return t
}

// calculateWidths 计算列宽
func (t *Table) calculateWidths() {
	// 初始化为表头宽度
	for i, h := range t.Headers {
		t.MaxWidths[i] = displayWidth(h)
	}

	// 检查所有行
	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(t.MaxWidths) {
				w := displayWidth(stripAnsi(cell))
				if w > t.MaxWidths[i] {
					t.MaxWidths[i] = w
				}
			}
		}
	}
}

// displayWidth 计算显示宽度（考虑中文字符）
func displayWidth(s string) int {
	width := 0
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF || // CJK统一汉字
			r >= 0x3000 && r <= 0x303F || // CJK标点
			r >= 0xFF00 && r <= 0xFFEF { // 全角字符
			width += 2
		} else {
			width += 1
		}
	}
	return width
}

// padRight 右填充（考虑中文）
func padRight(s string, width int) string {
	currentWidth := displayWidth(s)
	if currentWidth >= width {
		return s
	}
	return s + strings.Repeat(" ", width-currentWidth)
}

// Render 渲染表格
func (t *Table) Render() string {
	if len(t.Headers) == 0 {
		return ""
	}

	t.calculateWidths()

	var sb strings.Builder
	b := t.BorderStyle
	pad := strings.Repeat(" ", t.Padding)

	// 顶部边框
	sb.WriteString(Dim)
	sb.WriteString(b.TopLeft)
	for i, w := range t.MaxWidths {
		sb.WriteString(strings.Repeat(b.Horizontal, w+t.Padding*2))
		if i < len(t.MaxWidths)-1 {
			sb.WriteString(b.TopT)
		}
	}
	sb.WriteString(b.TopRight)
	sb.WriteString(Reset)
	sb.WriteString("\n")

	// 表头
	sb.WriteString(Dim + b.Vertical + Reset)
	for i, h := range t.Headers {
		sb.WriteString(pad)
		sb.WriteString(t.HeaderColor + Bold)
		sb.WriteString(padRight(h, t.MaxWidths[i]))
		sb.WriteString(Reset)
		sb.WriteString(pad)
		sb.WriteString(Dim + b.Vertical + Reset)
	}
	sb.WriteString("\n")

	// 表头分隔线
	sb.WriteString(Dim)
	sb.WriteString(b.LeftT)
	for i, w := range t.MaxWidths {
		sb.WriteString(strings.Repeat(b.Horizontal, w+t.Padding*2))
		if i < len(t.MaxWidths)-1 {
			sb.WriteString(b.Cross)
		}
	}
	sb.WriteString(b.RightT)
	sb.WriteString(Reset)
	sb.WriteString("\n")

	// 数据行
	for rowIdx, row := range t.Rows {
		rowColor := ""
		if len(t.RowColors) > 0 {
			rowColor = t.RowColors[rowIdx%len(t.RowColors)]
		}

		sb.WriteString(Dim + b.Vertical + Reset)
		for i, cell := range row {
			sb.WriteString(pad)
			sb.WriteString(rowColor)
			// 去除 ANSI 码计算实际宽度
			plainCell := stripAnsi(cell)
			sb.WriteString(cell)
			// 补充空格
			extra := t.MaxWidths[i] - displayWidth(plainCell)
			if extra > 0 {
				sb.WriteString(strings.Repeat(" ", extra))
			}
			sb.WriteString(Reset)
			sb.WriteString(pad)
			sb.WriteString(Dim + b.Vertical + Reset)
		}
		sb.WriteString("\n")
	}

	// 底部边框
	sb.WriteString(Dim)
	sb.WriteString(b.BottomLeft)
	for i, w := range t.MaxWidths {
		sb.WriteString(strings.Repeat(b.Horizontal, w+t.Padding*2))
		if i < len(t.MaxWidths)-1 {
			sb.WriteString(b.BottomT)
		}
	}
	sb.WriteString(b.BottomRight)
	sb.WriteString(Reset)

	return sb.String()
}

// String 实现 Stringer 接口
func (t *Table) String() string {
	return t.Render()
}

// Print 打印表格
func (t *Table) Print() {
	fmt.Println(t.Render())
}

// CompactTable 紧凑型表格（无边框）
type CompactTable struct {
	Headers   []string
	Rows      [][]string
	MaxWidths []int
	Separator string
}

// NewCompactTable 创建紧凑型表格
func NewCompactTable(headers ...string) *CompactTable {
	return &CompactTable{
		Headers:   headers,
		Rows:      make([][]string, 0),
		MaxWidths: make([]int, len(headers)),
		Separator: "  ",
	}
}

// AddRow 添加行
func (ct *CompactTable) AddRow(cells ...string) *CompactTable {
	row := make([]string, len(ct.Headers))
	for i := range row {
		if i < len(cells) {
			row[i] = cells[i]
		}
	}
	ct.Rows = append(ct.Rows, row)
	return ct
}

// calculateWidths 计算列宽
func (ct *CompactTable) calculateWidths() {
	for i, h := range ct.Headers {
		ct.MaxWidths[i] = displayWidth(h)
	}
	for _, row := range ct.Rows {
		for i, cell := range row {
			if i < len(ct.MaxWidths) {
				w := displayWidth(stripAnsi(cell))
				if w > ct.MaxWidths[i] {
					ct.MaxWidths[i] = w
				}
			}
		}
	}
}

// Render 渲染
func (ct *CompactTable) Render() string {
	ct.calculateWidths()

	var sb strings.Builder

	// 表头
	sb.WriteString("  ")
	for i, h := range ct.Headers {
		sb.WriteString(Dim)
		sb.WriteString(padRight(h, ct.MaxWidths[i]))
		sb.WriteString(Reset)
		if i < len(ct.Headers)-1 {
			sb.WriteString(ct.Separator)
		}
	}
	sb.WriteString("\n")

	// 分隔线
	sb.WriteString("  ")
	for i, w := range ct.MaxWidths {
		sb.WriteString(Dim)
		sb.WriteString(strings.Repeat("─", w))
		sb.WriteString(Reset)
		if i < len(ct.MaxWidths)-1 {
			sb.WriteString(ct.Separator)
		}
	}
	sb.WriteString("\n")

	// 数据行
	for _, row := range ct.Rows {
		sb.WriteString("  ")
		for i, cell := range row {
			plainCell := stripAnsi(cell)
			sb.WriteString(cell)
			extra := ct.MaxWidths[i] - displayWidth(plainCell)
			if extra > 0 {
				sb.WriteString(strings.Repeat(" ", extra))
			}
			if i < len(row)-1 {
				sb.WriteString(ct.Separator)
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// Print 打印
func (ct *CompactTable) Print() {
	fmt.Print(ct.Render())
}

// KeyValueTable 键值对表格
type KeyValueTable struct {
	Items      []KeyValueItem
	KeyColor   string
	ValueColor string
	Separator  string
	MaxKeyLen  int
}

// KeyValueItem 键值项
type KeyValueItem struct {
	Key   string
	Value string
}

// NewKeyValueTable 创建键值对表格
func NewKeyValueTable() *KeyValueTable {
	return &KeyValueTable{
		Items:      make([]KeyValueItem, 0),
		KeyColor:   Dim,
		ValueColor: BrightWhite,
		Separator:  ": ",
	}
}

// Add 添加键值对
func (kv *KeyValueTable) Add(key, value string) *KeyValueTable {
	kv.Items = append(kv.Items, KeyValueItem{Key: key, Value: value})
	w := displayWidth(key)
	if w > kv.MaxKeyLen {
		kv.MaxKeyLen = w
	}
	return kv
}

// Render 渲染
func (kv *KeyValueTable) Render() string {
	var sb strings.Builder

	for _, item := range kv.Items {
		sb.WriteString("  ")
		sb.WriteString(kv.KeyColor)
		sb.WriteString(padRight(item.Key, kv.MaxKeyLen))
		sb.WriteString(Reset)
		sb.WriteString(kv.Separator)
		sb.WriteString(kv.ValueColor)
		sb.WriteString(item.Value)
		sb.WriteString(Reset)
		sb.WriteString("\n")
	}

	return sb.String()
}

// Print 打印
func (kv *KeyValueTable) Print() {
	fmt.Print(kv.Render())
}

// TreeNode 树节点
type TreeNode struct {
	Name     string
	Children []*TreeNode
}

// NewTreeNode 创建树节点
func NewTreeNode(name string) *TreeNode {
	return &TreeNode{
		Name:     name,
		Children: make([]*TreeNode, 0),
	}
}

// AddChild 添加子节点
func (n *TreeNode) AddChild(child *TreeNode) *TreeNode {
	n.Children = append(n.Children, child)
	return n
}

// AddChildByName 通过名称添加子节点
func (n *TreeNode) AddChildByName(name string) *TreeNode {
	child := NewTreeNode(name)
	n.Children = append(n.Children, child)
	return child
}

// RenderTree 渲染树形结构
func RenderTree(root *TreeNode) string {
	var sb strings.Builder
	sb.WriteString(BrightCyan + root.Name + Reset + "\n")
	renderTreeNode(&sb, root, "", true)
	return sb.String()
}

func renderTreeNode(sb *strings.Builder, node *TreeNode, prefix string, isRoot bool) {
	for i, child := range node.Children {
		isLast := i == len(node.Children)-1

		// 当前节点的连接符
		connector := "├── "
		if isLast {
			connector = "└── "
		}

		sb.WriteString(Dim + prefix + connector + Reset)

		// 判断是否是目录（有子节点）
		if len(child.Children) > 0 {
			sb.WriteString(BrightBlue + child.Name + "/" + Reset)
		} else {
			sb.WriteString(child.Name)
		}
		sb.WriteString("\n")

		// 子节点的前缀
		childPrefix := prefix
		if isLast {
			childPrefix += "    "
		} else {
			childPrefix += "│   "
		}

		// 递归渲染子节点
		if len(child.Children) > 0 {
			renderTreeNode(sb, child, childPrefix, false)
		}
	}
}

// PrintTree 打印树
func PrintTree(root *TreeNode) {
	fmt.Print(RenderTree(root))
}

// ListItem 列表项显示
func ListItem(icon, text string, indent int) string {
	return fmt.Sprintf("%s%s %s",
		strings.Repeat("  ", indent),
		icon,
		text)
}

// BulletList 项目符号列表
func BulletList(items []string, bullet string) string {
	var sb strings.Builder
	for _, item := range items {
		sb.WriteString(fmt.Sprintf("  %s%s%s %s\n", Dim, bullet, Reset, item))
	}
	return sb.String()
}

// NumberedList 编号列表
func NumberedList(items []string) string {
	var sb strings.Builder
	for i, item := range items {
		sb.WriteString(fmt.Sprintf("  %s%d.%s %s\n", BrightGreen, i+1, Reset, item))
	}
	return sb.String()
}

// StatusBadge 状态徽章
func StatusBadge(status, text string) string {
	var color string
	switch status {
	case "success", "completed", "done":
		color = BrightGreen
	case "warning", "pending", "progress":
		color = BrightYellow
	case "error", "failed":
		color = BrightRed
	case "info":
		color = BrightBlue
	default:
		color = Dim
	}
	return fmt.Sprintf("%s[%s]%s", color, text, Reset)
}

// runeWidth 获取字符显示宽度
func runeWidth(r rune) int {
	if r >= 0x4E00 && r <= 0x9FFF ||
		r >= 0x3000 && r <= 0x303F ||
		r >= 0xFF00 && r <= 0xFFEF ||
		r >= 0x2E80 && r <= 0x2EFF ||
		r >= 0x3400 && r <= 0x4DBF {
		return 2
	}
	return 1
}

// TruncateString 截断字符串（保留中文显示宽度）
func TruncateString(s string, maxWidth int) string {
	if displayWidth(s) <= maxWidth {
		return s
	}

	width := 0
	var result strings.Builder
	for _, r := range s {
		rw := runeWidth(r)
		if width+rw > maxWidth-3 {
			result.WriteString("...")
			break
		}
		result.WriteRune(r)
		width += rw
	}
	return result.String()
}

// unused but keep for completeness
var _ = utf8.RuneCountInString
