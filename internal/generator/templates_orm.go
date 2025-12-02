package generator

// MiniORMTemplate mini-orm 项目模板
var MiniORMTemplate = ProjectTemplate{
	ID:            "mini-orm",
	Name:          "Mini ORM",
	Description:   "简化版 ORM 框架，类似 GORM",
	RequiredTechs: []string{"sql", "reflect", "orm"},
	Directories: []string{
		"cmd/example",
		"dialect",
		"schema",
		"session",
	},
	Files: []FileTemplate{
		{
			Path: "go.mod",
			Template: `module {{.ProjectName}}

go 1.21

require github.com/mattn/go-sqlite3 v1.14.19
`,
			Desc: "Go 模块定义",
		},
		{
			Path: "orm.go",
			Template: `package {{.PackageName}}

import (
	"database/sql"

	"{{.ProjectName}}/dialect"
	"{{.ProjectName}}/session"
)

// Engine ORM 引擎
type Engine struct {
	db      *sql.DB
	dialect dialect.Dialect
}

// NewEngine 创建 ORM 引擎
func NewEngine(driver, source string) (*Engine, error) {
	db, err := sql.Open(driver, source)
	if err != nil {
		return nil, err
	}

	// 测试连接
	if err = db.Ping(); err != nil {
		return nil, err
	}

	// 获取方言
	d, ok := dialect.GetDialect(driver)
	if !ok {
		return nil, err
	}

	return &Engine{
		db:      db,
		dialect: d,
	}, nil
}

// Close 关闭引擎
func (e *Engine) Close() error {
	return e.db.Close()
}

// NewSession 创建会话
func (e *Engine) NewSession() *session.Session {
	return session.New(e.db, e.dialect)
}

// Transaction 执行事务
func (e *Engine) Transaction(fn func(*session.Session) (interface{}, error)) (result interface{}, err error) {
	s := e.NewSession()

	if err = s.Begin(); err != nil {
		return nil, err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = s.Rollback()
			panic(p)
		} else if err != nil {
			_ = s.Rollback()
		} else {
			err = s.Commit()
		}
	}()

	return fn(s)
}
`,
			Desc: "ORM 引擎",
		},
		{
			Path: "dialect/dialect.go",
			Template: `package dialect

import "reflect"

// Dialect 数据库方言接口
type Dialect interface {
	// DataTypeOf 将 Go 类型转换为数据库类型
	DataTypeOf(typ reflect.Value) string
	// TableExistSQL 返回检查表是否存在的 SQL
	TableExistSQL(tableName string) (string, []interface{})
}

var dialects = map[string]Dialect{}

// RegisterDialect 注册方言
func RegisterDialect(name string, dialect Dialect) {
	dialects[name] = dialect
}

// GetDialect 获取方言
func GetDialect(name string) (Dialect, bool) {
	d, ok := dialects[name]
	return d, ok
}
`,
			Desc: "方言接口定义",
		},
		{
			Path: "dialect/sqlite3.go",
			Template: `package dialect

import "reflect"

// sqlite3Dialect SQLite3 方言
type sqlite3Dialect struct{}

func init() {
	RegisterDialect("sqlite3", &sqlite3Dialect{})
}

// DataTypeOf 类型映射
func (d *sqlite3Dialect) DataTypeOf(typ reflect.Value) string {
	switch typ.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return "integer"
	case reflect.Int64, reflect.Uint64:
		return "bigint"
	case reflect.Float32, reflect.Float64:
		return "real"
	case reflect.String:
		return "text"
	case reflect.Array, reflect.Slice:
		return "blob"
	case reflect.Struct:
		if _, ok := typ.Interface().(interface{ String() string }); ok {
			return "text"
		}
	}
	panic("unsupported type")
}

// TableExistSQL 检查表存在
func (d *sqlite3Dialect) TableExistSQL(tableName string) (string, []interface{}) {
	return "SELECT name FROM sqlite_master WHERE type='table' AND name=?", []interface{}{tableName}
}
`,
			Desc: "SQLite3 方言实现",
		},
		{
			Path: "schema/schema.go",
			Template: `package schema

import (
	"go/ast"
	"reflect"

	"{{.ProjectName}}/dialect"
)

// Field 字段定义
type Field struct {
	Name string // 字段名
	Type string // 数据库类型
	Tag  string // 约束标签
}

// Schema 模式定义
type Schema struct {
	Model      interface{}       // 模型对象
	Name       string            // 表名
	Fields     []*Field          // 字段列表
	FieldNames []string          // 字段名列表
	fieldMap   map[string]*Field // 字段映射
}

// GetField 获取字段
func (s *Schema) GetField(name string) *Field {
	return s.fieldMap[name]
}

// RecordValues 获取记录值
func (s *Schema) RecordValues(dest interface{}) []interface{} {
	destValue := reflect.Indirect(reflect.ValueOf(dest))
	var values []interface{}
	for _, field := range s.Fields {
		values = append(values, destValue.FieldByName(field.Name).Interface())
	}
	return values
}

// Parse 解析模型
func Parse(dest interface{}, d dialect.Dialect) *Schema {
	modelType := reflect.Indirect(reflect.ValueOf(dest)).Type()

	schema := &Schema{
		Model:    dest,
		Name:     modelType.Name(),
		fieldMap: make(map[string]*Field),
	}

	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		// 跳过匿名字段和非导出字段
		if !field.Anonymous && ast.IsExported(field.Name) {
			f := &Field{
				Name: field.Name,
				Type: d.DataTypeOf(reflect.Indirect(reflect.New(field.Type))),
			}

			// 解析 tag
			if tag, ok := field.Tag.Lookup("miniorm"); ok {
				f.Tag = tag
			}

			schema.Fields = append(schema.Fields, f)
			schema.FieldNames = append(schema.FieldNames, field.Name)
			schema.fieldMap[field.Name] = f
		}
	}

	return schema
}
`,
			Desc: "模式解析",
		},
		{
			Path: "session/session.go",
			Template: `package session

import (
	"database/sql"
	"strings"

	"{{.ProjectName}}/dialect"
	"{{.ProjectName}}/schema"
)

// Session 数据库会话
type Session struct {
	db       *sql.DB
	dialect  dialect.Dialect
	tx       *sql.Tx
	refTable *schema.Schema
	clause   Clause
	sql      strings.Builder
	sqlVars  []interface{}
}

// New 创建会话
func New(db *sql.DB, dialect dialect.Dialect) *Session {
	return &Session{
		db:      db,
		dialect: dialect,
	}
}

// Clear 清除状态
func (s *Session) Clear() {
	s.sql.Reset()
	s.sqlVars = nil
	s.clause = Clause{}
}

// DB 获取数据库连接
func (s *Session) DB() CommonDB {
	if s.tx != nil {
		return s.tx
	}
	return s.db
}

// CommonDB 通用数据库接口
type CommonDB interface {
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
	Exec(query string, args ...interface{}) (sql.Result, error)
}

// Raw 设置原始 SQL
func (s *Session) Raw(sql string, values ...interface{}) *Session {
	s.sql.WriteString(sql)
	s.sql.WriteString(" ")
	s.sqlVars = append(s.sqlVars, values...)
	return s
}

// Exec 执行 SQL
func (s *Session) Exec() (sql.Result, error) {
	defer s.Clear()
	return s.DB().Exec(s.sql.String(), s.sqlVars...)
}

// QueryRow 查询单行
func (s *Session) QueryRow() *sql.Row {
	defer s.Clear()
	return s.DB().QueryRow(s.sql.String(), s.sqlVars...)
}

// QueryRows 查询多行
func (s *Session) QueryRows() (*sql.Rows, error) {
	defer s.Clear()
	return s.DB().Query(s.sql.String(), s.sqlVars...)
}

// Begin 开始事务
func (s *Session) Begin() error {
	var err error
	s.tx, err = s.db.Begin()
	return err
}

// Commit 提交事务
func (s *Session) Commit() error {
	return s.tx.Commit()
}

// Rollback 回滚事务
func (s *Session) Rollback() error {
	return s.tx.Rollback()
}
`,
			Desc: "数据库会话",
		},
		{
			Path: "session/table.go",
			Template: `package session

import (
	"fmt"
	"reflect"
	"strings"

	"{{.ProjectName}}/schema"
)

// Model 设置模型
func (s *Session) Model(value interface{}) *Session {
	if s.refTable == nil || reflect.TypeOf(value) != reflect.TypeOf(s.refTable.Model) {
		s.refTable = schema.Parse(value, s.dialect)
	}
	return s
}

// RefTable 获取模式
func (s *Session) RefTable() *schema.Schema {
	return s.refTable
}

// CreateTable 创建表
func (s *Session) CreateTable() error {
	table := s.RefTable()
	var columns []string

	for _, field := range table.Fields {
		column := fmt.Sprintf("%s %s %s", field.Name, field.Type, field.Tag)
		columns = append(columns, column)
	}

	sql := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)",
		table.Name, strings.Join(columns, ", "))

	_, err := s.Raw(sql).Exec()
	return err
}

// DropTable 删除表
func (s *Session) DropTable() error {
	sql := fmt.Sprintf("DROP TABLE IF EXISTS %s", s.RefTable().Name)
	_, err := s.Raw(sql).Exec()
	return err
}

// HasTable 检查表是否存在
func (s *Session) HasTable() bool {
	sql, args := s.dialect.TableExistSQL(s.RefTable().Name)
	row := s.Raw(sql, args...).QueryRow()
	var name string
	_ = row.Scan(&name)
	return name == s.RefTable().Name
}
`,
			Desc: "表操作",
		},
		{
			Path: "session/clause.go",
			Template: `package session

import (
	"fmt"
	"strings"
)

// ClauseType 子句类型
type ClauseType int

const (
	INSERT ClauseType = iota
	VALUES
	SELECT
	LIMIT
	WHERE
	ORDERBY
	UPDATE
	DELETE
	COUNT
)

// Clause SQL 子句构建器
type Clause struct {
	sql     map[ClauseType]string
	sqlVars map[ClauseType][]interface{}
}

// Set 设置子句
func (c *Clause) Set(name ClauseType, vars ...interface{}) {
	if c.sql == nil {
		c.sql = make(map[ClauseType]string)
		c.sqlVars = make(map[ClauseType][]interface{})
	}

	sql, vars := generators[name](vars...)
	c.sql[name] = sql
	c.sqlVars[name] = vars
}

// Build 构建 SQL
func (c *Clause) Build(orders ...ClauseType) (string, []interface{}) {
	var sqls []string
	var vars []interface{}

	for _, order := range orders {
		if sql, ok := c.sql[order]; ok {
			sqls = append(sqls, sql)
			vars = append(vars, c.sqlVars[order]...)
		}
	}

	return strings.Join(sqls, " "), vars
}

// 生成器映射
var generators = map[ClauseType]func(values ...interface{}) (string, []interface{}){
	INSERT:  genInsert,
	VALUES:  genValues,
	SELECT:  genSelect,
	LIMIT:   genLimit,
	WHERE:   genWhere,
	ORDERBY: genOrderBy,
	UPDATE:  genUpdate,
	DELETE:  genDelete,
	COUNT:   genCount,
}

func genInsert(values ...interface{}) (string, []interface{}) {
	tableName := values[0].(string)
	fields := values[1].([]string)
	return fmt.Sprintf("INSERT INTO %s (%s)", tableName, strings.Join(fields, ", ")), nil
}

func genValues(values ...interface{}) (string, []interface{}) {
	var bindStr string
	var sql strings.Builder
	var vars []interface{}

	sql.WriteString("VALUES ")

	for i, value := range values {
		v := value.([]interface{})
		if bindStr == "" {
			bindStr = genBindVars(len(v))
		}
		sql.WriteString(fmt.Sprintf("(%v)", bindStr))
		if i+1 != len(values) {
			sql.WriteString(", ")
		}
		vars = append(vars, v...)
	}

	return sql.String(), vars
}

func genSelect(values ...interface{}) (string, []interface{}) {
	tableName := values[0].(string)
	fields := values[1].([]string)
	return fmt.Sprintf("SELECT %s FROM %s", strings.Join(fields, ", "), tableName), nil
}

func genLimit(values ...interface{}) (string, []interface{}) {
	return "LIMIT ?", values
}

func genWhere(values ...interface{}) (string, []interface{}) {
	desc := values[0].(string)
	return fmt.Sprintf("WHERE %s", desc), values[1:]
}

func genOrderBy(values ...interface{}) (string, []interface{}) {
	return fmt.Sprintf("ORDER BY %s", values[0].(string)), nil
}

func genUpdate(values ...interface{}) (string, []interface{}) {
	tableName := values[0].(string)
	m := values[1].(map[string]interface{})
	var keys []string
	var vars []interface{}
	for k, v := range m {
		keys = append(keys, k+" = ?")
		vars = append(vars, v)
	}
	return fmt.Sprintf("UPDATE %s SET %s", tableName, strings.Join(keys, ", ")), vars
}

func genDelete(values ...interface{}) (string, []interface{}) {
	return fmt.Sprintf("DELETE FROM %s", values[0].(string)), nil
}

func genCount(values ...interface{}) (string, []interface{}) {
	return genSelect(values[0], []string{"count(*)"})
}

func genBindVars(num int) string {
	vars := make([]string, num)
	for i := 0; i < num; i++ {
		vars[i] = "?"
	}
	return strings.Join(vars, ", ")
}
`,
			Desc: "SQL 子句构建器",
		},
		{
			Path: "session/record.go",
			Template: `package session

import (
	"reflect"
)

// Insert 插入记录
func (s *Session) Insert(values ...interface{}) (int64, error) {
	recordValues := make([]interface{}, 0)
	for _, value := range values {
		s.Model(value)
		table := s.RefTable()
		s.clause.Set(INSERT, table.Name, table.FieldNames)
		recordValues = append(recordValues, table.RecordValues(value))
	}

	s.clause.Set(VALUES, recordValues...)
	sql, vars := s.clause.Build(INSERT, VALUES)
	result, err := s.Raw(sql, vars...).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Find 查询记录
func (s *Session) Find(values interface{}) error {
	destSlice := reflect.Indirect(reflect.ValueOf(values))
	destType := destSlice.Type().Elem()
	table := s.Model(reflect.New(destType).Elem().Interface()).RefTable()

	s.clause.Set(SELECT, table.Name, table.FieldNames)
	sql, vars := s.clause.Build(SELECT, WHERE, ORDERBY, LIMIT)
	rows, err := s.Raw(sql, vars...).QueryRows()
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		dest := reflect.New(destType).Elem()
		var values []interface{}
		for _, name := range table.FieldNames {
			values = append(values, dest.FieldByName(name).Addr().Interface())
		}
		if err := rows.Scan(values...); err != nil {
			return err
		}
		destSlice.Set(reflect.Append(destSlice, dest))
	}

	return rows.Err()
}

// First 查询第一条
func (s *Session) First(value interface{}) error {
	dest := reflect.Indirect(reflect.ValueOf(value))
	destSlice := reflect.New(reflect.SliceOf(dest.Type())).Elem()
	if err := s.Limit(1).Find(destSlice.Addr().Interface()); err != nil {
		return err
	}
	if destSlice.Len() == 0 {
		return nil
	}
	dest.Set(destSlice.Index(0))
	return nil
}

// Update 更新记录
func (s *Session) Update(kv ...interface{}) (int64, error) {
	m := make(map[string]interface{})
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}

	s.clause.Set(UPDATE, s.RefTable().Name, m)
	sql, vars := s.clause.Build(UPDATE, WHERE)
	result, err := s.Raw(sql, vars...).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Delete 删除记录
func (s *Session) Delete() (int64, error) {
	s.clause.Set(DELETE, s.RefTable().Name)
	sql, vars := s.clause.Build(DELETE, WHERE)
	result, err := s.Raw(sql, vars...).Exec()
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Count 计数
func (s *Session) Count() (int64, error) {
	s.clause.Set(COUNT, s.RefTable().Name)
	sql, vars := s.clause.Build(COUNT, WHERE)
	row := s.Raw(sql, vars...).QueryRow()
	var count int64
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// Where 条件
func (s *Session) Where(desc string, args ...interface{}) *Session {
	var vars []interface{}
	vars = append(vars, desc)
	vars = append(vars, args...)
	s.clause.Set(WHERE, vars...)
	return s
}

// Limit 限制数量
func (s *Session) Limit(num int) *Session {
	s.clause.Set(LIMIT, num)
	return s
}

// OrderBy 排序
func (s *Session) OrderBy(desc string) *Session {
	s.clause.Set(ORDERBY, desc)
	return s
}
`,
			Desc: "CRUD 操作",
		},
		{
			Path: "cmd/example/main.go",
			Template: `package main

import (
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"{{.ProjectName}}"
)

// User 用户模型
type User struct {
	ID   int64  ` + "`miniorm:\"PRIMARY KEY\"`" + `
	Name string
	Age  int
}

func main() {
	// 创建 ORM 引擎
	engine, err := {{.PackageName}}.NewEngine("sqlite3", "test.db")
	if err != nil {
		panic(err)
	}
	defer engine.Close()

	// 创建会话
	s := engine.NewSession()

	// 创建表
	s.Model(&User{})
	_ = s.DropTable()
	_ = s.CreateTable()

	// 插入数据
	s.Model(&User{})
	affected, _ := s.Insert(
		&User{ID: 1, Name: "Alice", Age: 25},
		&User{ID: 2, Name: "Bob", Age: 30},
		&User{ID: 3, Name: "Charlie", Age: 35},
	)
	fmt.Printf("Inserted %d rows\n", affected)

	// 查询所有
	var users []User
	s.Model(&User{}).Find(&users)
	fmt.Printf("All users: %v\n", users)

	// 条件查询
	var user User
	s.Model(&User{}).Where("Name = ?", "Alice").First(&user)
	fmt.Printf("Found user: %v\n", user)

	// 更新
	s.Model(&User{}).Where("ID = ?", 1).Update("Age", 26)

	// 计数
	count, _ := s.Model(&User{}).Where("Age > ?", 25).Count()
	fmt.Printf("Users older than 25: %d\n", count)

	// 事务
	_, err = engine.Transaction(func(s *{{.PackageName}}.session.Session) (interface{}, error) {
		s.Model(&User{})
		_, err := s.Insert(&User{ID: 4, Name: "Dave", Age: 40})
		return nil, err
	})
	if err != nil {
		fmt.Printf("Transaction failed: %v\n", err)
	}

	// 最终结果
	s.Model(&User{}).OrderBy("ID").Find(&users)
	fmt.Printf("Final users: %v\n", users)
}
`,
			Desc: "使用示例",
		},
		{
			Path: "README.md",
			Template: `# {{.ProjectName}}

简化版 ORM 框架，用于学习 ORM 核心技术。

## 学习要点

- **反射**: 运行时解析结构体
- **Schema**: 模型到表结构映射
- **链式调用**: 流畅的 API 设计
- **事务**: 数据库事务支持

## 使用方法

` + "```go" + `
// 定义模型
type User struct {
    ID   int64  ` + "`miniorm:\"PRIMARY KEY\"`" + `
    Name string
    Age  int
}

// 创建引擎
engine, _ := {{.PackageName}}.NewEngine("sqlite3", "test.db")
s := engine.NewSession()

// 创建表
s.Model(&User{}).CreateTable()

// 插入
s.Insert(&User{Name: "Alice", Age: 25})

// 查询
var users []User
s.Model(&User{}).Where("Age > ?", 20).Find(&users)

// 更新
s.Model(&User{}).Where("ID = ?", 1).Update("Age", 26)

// 删除
s.Model(&User{}).Where("ID = ?", 1).Delete()
` + "```" + `

## 功能特性

- [x] 表创建/删除
- [x] 插入记录
- [x] 条件查询 (Where/Limit/OrderBy)
- [x] 更新/删除
- [x] 事务支持
- [ ] 关联查询 (待实现)
- [ ] 迁移工具 (待实现)

## 运行示例

` + "```bash" + `
cd cmd/example
go run main.go
` + "```" + `

## 扩展练习

1. 添加 MySQL 方言支持
2. 实现关联查询 (HasOne, HasMany)
3. 添加钩子函数 (BeforeCreate, AfterCreate)
4. 实现软删除

## 参考资料

- [GORM](https://gorm.io/)
- [7days-golang ORM](https://geektutu.com/post/geeorm.html)
`,
			Desc: "项目说明文档",
		},
	},
}
