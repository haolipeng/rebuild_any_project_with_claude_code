package generator

// MiniRedisTemplate mini-redis 项目模板
var MiniRedisTemplate = ProjectTemplate{
	ID:            "mini-redis",
	Name:          "Mini Redis",
	Description:   "简化版 Redis 内存数据库",
	RequiredTechs: []string{"tcp", "protocol", "storage"},
	Directories: []string{
		"cmd/mini-redis",
		"internal/server",
		"internal/storage",
		"internal/protocol",
	},
	Files: []FileTemplate{
		{
			Path: "go.mod",
			Template: `module {{.ProjectName}}

go 1.21
`,
			Desc: "Go 模块定义",
		},
		{
			Path: "cmd/mini-redis/main.go",
			Template: `package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"{{.ProjectName}}/internal/server"
)

func main() {
	// 命令行参数
	port := flag.Int("port", 6379, "Server port")
	flag.Parse()

	// 创建服务器
	addr := fmt.Sprintf(":%d", *port)
	srv := server.New(addr)

	// 优雅关闭
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		srv.Close()
	}()

	// 启动服务
	fmt.Printf("Mini Redis server listening on %s\n", addr)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
`,
			Desc: "服务器入口",
		},
		{
			Path: "internal/server/server.go",
			Template: `package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"

	"{{.ProjectName}}/internal/protocol"
	"{{.ProjectName}}/internal/storage"
)

// Server Redis 服务器
type Server struct {
	addr     string
	listener net.Listener
	store    *storage.Store
	clients  map[net.Conn]bool
	mu       sync.Mutex
	quit     chan struct{}
}

// New 创建服务器
func New(addr string) *Server {
	return &Server{
		addr:    addr,
		store:   storage.New(),
		clients: make(map[net.Conn]bool),
		quit:    make(chan struct{}),
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	for {
		select {
		case <-s.quit:
			return nil
		default:
			conn, err := s.listener.Accept()
			if err != nil {
				select {
				case <-s.quit:
					return nil
				default:
					log.Printf("Accept error: %v", err)
					continue
				}
			}
			go s.handleConnection(conn)
		}
	}
}

// Close 关闭服务器
func (s *Server) Close() error {
	close(s.quit)
	if s.listener != nil {
		s.listener.Close()
	}
	s.mu.Lock()
	for conn := range s.clients {
		conn.Close()
	}
	s.mu.Unlock()
	return nil
}

// handleConnection 处理客户端连接
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	s.mu.Lock()
	s.clients[conn] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
	}()

	reader := bufio.NewReader(conn)
	parser := protocol.NewParser(reader)

	for {
		// 解析命令
		cmd, err := parser.Parse()
		if err != nil {
			if err == io.EOF {
				return
			}
			log.Printf("Parse error: %v", err)
			conn.Write(protocol.EncodeError("ERR " + err.Error()))
			continue
		}

		// 执行命令
		result := s.executeCommand(cmd)
		conn.Write(result)
	}
}

// executeCommand 执行命令
func (s *Server) executeCommand(cmd *protocol.Command) []byte {
	if len(cmd.Args) == 0 {
		return protocol.EncodeError("ERR empty command")
	}

	command := strings.ToUpper(cmd.Args[0])
	args := cmd.Args[1:]

	switch command {
	case "PING":
		return s.handlePing(args)
	case "SET":
		return s.handleSet(args)
	case "GET":
		return s.handleGet(args)
	case "DEL":
		return s.handleDel(args)
	case "EXISTS":
		return s.handleExists(args)
	case "EXPIRE":
		return s.handleExpire(args)
	case "TTL":
		return s.handleTTL(args)
	case "KEYS":
		return s.handleKeys(args)
	case "LPUSH":
		return s.handleLPush(args)
	case "RPUSH":
		return s.handleRPush(args)
	case "LPOP":
		return s.handleLPop(args)
	case "RPOP":
		return s.handleRPop(args)
	case "LRANGE":
		return s.handleLRange(args)
	case "HSET":
		return s.handleHSet(args)
	case "HGET":
		return s.handleHGet(args)
	case "HGETALL":
		return s.handleHGetAll(args)
	case "INCR":
		return s.handleIncr(args)
	case "DECR":
		return s.handleDecr(args)
	case "INFO":
		return s.handleInfo()
	case "DBSIZE":
		return s.handleDBSize()
	case "FLUSHDB":
		return s.handleFlushDB()
	default:
		return protocol.EncodeError(fmt.Sprintf("ERR unknown command '%s'", command))
	}
}

// 命令处理函数
func (s *Server) handlePing(args []string) []byte {
	if len(args) > 0 {
		return protocol.EncodeString(args[0])
	}
	return protocol.EncodeString("PONG")
}

func (s *Server) handleSet(args []string) []byte {
	if len(args) < 2 {
		return protocol.EncodeError("ERR wrong number of arguments for 'set' command")
	}
	s.store.Set(args[0], args[1])
	return protocol.EncodeString("OK")
}

func (s *Server) handleGet(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'get' command")
	}
	value, ok := s.store.Get(args[0])
	if !ok {
		return protocol.EncodeNull()
	}
	return protocol.EncodeBulkString(value)
}

func (s *Server) handleDel(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'del' command")
	}
	count := 0
	for _, key := range args {
		if s.store.Del(key) {
			count++
		}
	}
	return protocol.EncodeInteger(count)
}

func (s *Server) handleExists(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'exists' command")
	}
	count := 0
	for _, key := range args {
		if s.store.Exists(key) {
			count++
		}
	}
	return protocol.EncodeInteger(count)
}

func (s *Server) handleExpire(args []string) []byte {
	if len(args) < 2 {
		return protocol.EncodeError("ERR wrong number of arguments for 'expire' command")
	}
	var seconds int
	fmt.Sscanf(args[1], "%d", &seconds)
	if s.store.Expire(args[0], seconds) {
		return protocol.EncodeInteger(1)
	}
	return protocol.EncodeInteger(0)
}

func (s *Server) handleTTL(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'ttl' command")
	}
	ttl := s.store.TTL(args[0])
	return protocol.EncodeInteger(ttl)
}

func (s *Server) handleKeys(args []string) []byte {
	pattern := "*"
	if len(args) > 0 {
		pattern = args[0]
	}
	keys := s.store.Keys(pattern)
	return protocol.EncodeArray(keys)
}

func (s *Server) handleLPush(args []string) []byte {
	if len(args) < 2 {
		return protocol.EncodeError("ERR wrong number of arguments for 'lpush' command")
	}
	length := s.store.LPush(args[0], args[1:]...)
	return protocol.EncodeInteger(length)
}

func (s *Server) handleRPush(args []string) []byte {
	if len(args) < 2 {
		return protocol.EncodeError("ERR wrong number of arguments for 'rpush' command")
	}
	length := s.store.RPush(args[0], args[1:]...)
	return protocol.EncodeInteger(length)
}

func (s *Server) handleLPop(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'lpop' command")
	}
	value, ok := s.store.LPop(args[0])
	if !ok {
		return protocol.EncodeNull()
	}
	return protocol.EncodeBulkString(value)
}

func (s *Server) handleRPop(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'rpop' command")
	}
	value, ok := s.store.RPop(args[0])
	if !ok {
		return protocol.EncodeNull()
	}
	return protocol.EncodeBulkString(value)
}

func (s *Server) handleLRange(args []string) []byte {
	if len(args) < 3 {
		return protocol.EncodeError("ERR wrong number of arguments for 'lrange' command")
	}
	var start, stop int
	fmt.Sscanf(args[1], "%d", &start)
	fmt.Sscanf(args[2], "%d", &stop)
	values := s.store.LRange(args[0], start, stop)
	return protocol.EncodeArray(values)
}

func (s *Server) handleHSet(args []string) []byte {
	if len(args) < 3 {
		return protocol.EncodeError("ERR wrong number of arguments for 'hset' command")
	}
	count := s.store.HSet(args[0], args[1], args[2])
	return protocol.EncodeInteger(count)
}

func (s *Server) handleHGet(args []string) []byte {
	if len(args) < 2 {
		return protocol.EncodeError("ERR wrong number of arguments for 'hget' command")
	}
	value, ok := s.store.HGet(args[0], args[1])
	if !ok {
		return protocol.EncodeNull()
	}
	return protocol.EncodeBulkString(value)
}

func (s *Server) handleHGetAll(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'hgetall' command")
	}
	values := s.store.HGetAll(args[0])
	return protocol.EncodeArray(values)
}

func (s *Server) handleIncr(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'incr' command")
	}
	value, err := s.store.Incr(args[0])
	if err != nil {
		return protocol.EncodeError("ERR " + err.Error())
	}
	return protocol.EncodeInteger(int(value))
}

func (s *Server) handleDecr(args []string) []byte {
	if len(args) < 1 {
		return protocol.EncodeError("ERR wrong number of arguments for 'decr' command")
	}
	value, err := s.store.Decr(args[0])
	if err != nil {
		return protocol.EncodeError("ERR " + err.Error())
	}
	return protocol.EncodeInteger(int(value))
}

func (s *Server) handleInfo() []byte {
	info := fmt.Sprintf("# Server\nredis_version:mini-redis\n# Keyspace\ndb0:keys=%d", s.store.Size())
	return protocol.EncodeBulkString(info)
}

func (s *Server) handleDBSize() []byte {
	return protocol.EncodeInteger(s.store.Size())
}

func (s *Server) handleFlushDB() []byte {
	s.store.FlushDB()
	return protocol.EncodeString("OK")
}
`,
			Desc: "TCP 服务器和命令处理",
		},
		{
			Path: "internal/protocol/parser.go",
			Template: `package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// Command 命令结构
type Command struct {
	Args []string
}

// Parser RESP 协议解析器
type Parser struct {
	reader *bufio.Reader
}

// NewParser 创建解析器
func NewParser(reader *bufio.Reader) *Parser {
	return &Parser{reader: reader}
}

// Parse 解析命令
// RESP 协议格式:
// *<count>\r\n
// $<len>\r\n<data>\r\n
// ...
func (p *Parser) Parse() (*Command, error) {
	line, err := p.readLine()
	if err != nil {
		return nil, err
	}

	if len(line) == 0 {
		return nil, fmt.Errorf("empty line")
	}

	switch line[0] {
	case '*':
		// 数组
		return p.parseArray(line)
	case '+':
		// 简单字符串
		return &Command{Args: []string{string(line[1:])}}, nil
	case '$':
		// 批量字符串
		str, err := p.parseBulkString(line)
		if err != nil {
			return nil, err
		}
		return &Command{Args: []string{str}}, nil
	default:
		// 内联命令 (空格分隔)
		return p.parseInline(line)
	}
}

// parseArray 解析数组
func (p *Parser) parseArray(line []byte) (*Command, error) {
	count, err := strconv.Atoi(string(line[1:]))
	if err != nil {
		return nil, fmt.Errorf("invalid array length: %s", line)
	}

	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		line, err := p.readLine()
		if err != nil {
			return nil, err
		}

		if len(line) == 0 || line[0] != '$' {
			return nil, fmt.Errorf("expected bulk string, got: %s", line)
		}

		str, err := p.parseBulkString(line)
		if err != nil {
			return nil, err
		}
		args = append(args, str)
	}

	return &Command{Args: args}, nil
}

// parseBulkString 解析批量字符串
func (p *Parser) parseBulkString(line []byte) (string, error) {
	length, err := strconv.Atoi(string(line[1:]))
	if err != nil {
		return "", fmt.Errorf("invalid bulk string length: %s", line)
	}

	if length == -1 {
		return "", nil // null
	}

	// 读取指定长度的数据
	data := make([]byte, length+2) // +2 for \r\n
	_, err = io.ReadFull(p.reader, data)
	if err != nil {
		return "", err
	}

	return string(data[:length]), nil
}

// parseInline 解析内联命令
func (p *Parser) parseInline(line []byte) (*Command, error) {
	args := make([]string, 0)
	current := make([]byte, 0)

	for _, b := range line {
		if b == ' ' || b == '\t' {
			if len(current) > 0 {
				args = append(args, string(current))
				current = current[:0]
			}
		} else {
			current = append(current, b)
		}
	}
	if len(current) > 0 {
		args = append(args, string(current))
	}

	return &Command{Args: args}, nil
}

// readLine 读取一行
func (p *Parser) readLine() ([]byte, error) {
	line, err := p.reader.ReadBytes('\n')
	if err != nil {
		return nil, err
	}

	// 移除 \r\n
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		line = line[:len(line)-2]
	} else if len(line) >= 1 {
		line = line[:len(line)-1]
	}

	return line, nil
}
`,
			Desc: "RESP 协议解析器",
		},
		{
			Path: "internal/protocol/encoder.go",
			Template: `package protocol

import (
	"fmt"
	"strconv"
)

// RESP 协议编码函数

// EncodeString 编码简单字符串 +OK\r\n
func EncodeString(s string) []byte {
	return []byte(fmt.Sprintf("+%s\r\n", s))
}

// EncodeError 编码错误 -ERR message\r\n
func EncodeError(s string) []byte {
	return []byte(fmt.Sprintf("-%s\r\n", s))
}

// EncodeInteger 编码整数 :123\r\n
func EncodeInteger(n int) []byte {
	return []byte(fmt.Sprintf(":%d\r\n", n))
}

// EncodeBulkString 编码批量字符串 $len\r\ndata\r\n
func EncodeBulkString(s string) []byte {
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(s), s))
}

// EncodeNull 编码 null $-1\r\n
func EncodeNull() []byte {
	return []byte("$-1\r\n")
}

// EncodeArray 编码数组 *count\r\n...
func EncodeArray(items []string) []byte {
	result := []byte(fmt.Sprintf("*%d\r\n", len(items)))
	for _, item := range items {
		result = append(result, EncodeBulkString(item)...)
	}
	return result
}

// EncodeInt64 编码 int64
func EncodeInt64(n int64) []byte {
	return []byte(":" + strconv.FormatInt(n, 10) + "\r\n")
}
`,
			Desc: "RESP 协议编码器",
		},
		{
			Path: "internal/storage/store.go",
			Template: `package storage

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ValueType 值类型
type ValueType int

const (
	TypeString ValueType = iota
	TypeList
	TypeHash
)

// Entry 存储条目
type Entry struct {
	Value    interface{}
	Type     ValueType
	ExpireAt *time.Time
}

// Store 数据存储
type Store struct {
	data map[string]*Entry
	mu   sync.RWMutex
}

// New 创建存储
func New() *Store {
	s := &Store{
		data: make(map[string]*Entry),
	}
	// 启动过期清理协程
	go s.cleanupExpired()
	return s
}

// cleanupExpired 清理过期键
func (s *Store) cleanupExpired() {
	ticker := time.NewTicker(time.Second)
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for key, entry := range s.data {
			if entry.ExpireAt != nil && entry.ExpireAt.Before(now) {
				delete(s.data, key)
			}
		}
		s.mu.Unlock()
	}
}

// isExpired 检查是否过期
func (s *Store) isExpired(entry *Entry) bool {
	if entry.ExpireAt == nil {
		return false
	}
	return entry.ExpireAt.Before(time.Now())
}

// Set 设置字符串值
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = &Entry{
		Value: value,
		Type:  TypeString,
	}
}

// Get 获取字符串值
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok || s.isExpired(entry) {
		return "", false
	}
	if entry.Type != TypeString {
		return "", false
	}
	return entry.Value.(string), true
}

// Del 删除键
func (s *Store) Del(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return true
	}
	return false
}

// Exists 检查键是否存在
func (s *Store) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.data[key]
	if !ok || s.isExpired(entry) {
		return false
	}
	return true
}

// Expire 设置过期时间
func (s *Store) Expire(key string, seconds int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.data[key]
	if !ok {
		return false
	}
	expireAt := time.Now().Add(time.Duration(seconds) * time.Second)
	entry.ExpireAt = &expireAt
	return true
}

// TTL 获取剩余生存时间
func (s *Store) TTL(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.data[key]
	if !ok {
		return -2 // 键不存在
	}
	if entry.ExpireAt == nil {
		return -1 // 没有过期时间
	}
	ttl := int(time.Until(*entry.ExpireAt).Seconds())
	if ttl < 0 {
		return -2
	}
	return ttl
}

// Keys 获取匹配的键
func (s *Store) Keys(pattern string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]string, 0)
	for key, entry := range s.data {
		if s.isExpired(entry) {
			continue
		}
		if matchPattern(pattern, key) {
			result = append(result, key)
		}
	}
	return result
}

// matchPattern 简单的模式匹配 (* 匹配任意)
func matchPattern(pattern, key string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		return strings.Contains(key, pattern[1:len(pattern)-1])
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(key, pattern[1:])
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(key, pattern[:len(pattern)-1])
	}
	return pattern == key
}

// LPush 左侧插入列表
func (s *Store) LPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		entry = &Entry{
			Value: make([]string, 0),
			Type:  TypeList,
		}
		s.data[key] = entry
	}

	list := entry.Value.([]string)
	// 反向插入到头部
	for i := len(values) - 1; i >= 0; i-- {
		list = append([]string{values[i]}, list...)
	}
	entry.Value = list
	return len(list)
}

// RPush 右侧插入列表
func (s *Store) RPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		entry = &Entry{
			Value: make([]string, 0),
			Type:  TypeList,
		}
		s.data[key] = entry
	}

	list := entry.Value.([]string)
	list = append(list, values...)
	entry.Value = list
	return len(list)
}

// LPop 左侧弹出
func (s *Store) LPop(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok || entry.Type != TypeList {
		return "", false
	}

	list := entry.Value.([]string)
	if len(list) == 0 {
		return "", false
	}

	value := list[0]
	entry.Value = list[1:]
	return value, true
}

// RPop 右侧弹出
func (s *Store) RPop(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok || entry.Type != TypeList {
		return "", false
	}

	list := entry.Value.([]string)
	if len(list) == 0 {
		return "", false
	}

	value := list[len(list)-1]
	entry.Value = list[:len(list)-1]
	return value, true
}

// LRange 获取列表范围
func (s *Store) LRange(key string, start, stop int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok || entry.Type != TypeList {
		return []string{}
	}

	list := entry.Value.([]string)
	length := len(list)

	// 处理负数索引
	if start < 0 {
		start = length + start
	}
	if stop < 0 {
		stop = length + stop
	}

	// 边界检查
	if start < 0 {
		start = 0
	}
	if stop >= length {
		stop = length - 1
	}
	if start > stop || start >= length {
		return []string{}
	}

	return list[start : stop+1]
}

// HSet 设置哈希字段
func (s *Store) HSet(key, field, value string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		entry = &Entry{
			Value: make(map[string]string),
			Type:  TypeHash,
		}
		s.data[key] = entry
	}

	hash := entry.Value.(map[string]string)
	_, exists := hash[field]
	hash[field] = value

	if exists {
		return 0 // 更新
	}
	return 1 // 新增
}

// HGet 获取哈希字段
func (s *Store) HGet(key, field string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok || entry.Type != TypeHash {
		return "", false
	}

	hash := entry.Value.(map[string]string)
	value, ok := hash[field]
	return value, ok
}

// HGetAll 获取所有哈希字段
func (s *Store) HGetAll(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok || entry.Type != TypeHash {
		return []string{}
	}

	hash := entry.Value.(map[string]string)
	result := make([]string, 0, len(hash)*2)
	for k, v := range hash {
		result = append(result, k, v)
	}
	return result
}

// Incr 自增
func (s *Store) Incr(key string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		s.data[key] = &Entry{Value: "1", Type: TypeString}
		return 1, nil
	}

	if entry.Type != TypeString {
		return 0, fmt.Errorf("value is not a string")
	}

	value, err := strconv.ParseInt(entry.Value.(string), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("value is not an integer")
	}

	value++
	entry.Value = strconv.FormatInt(value, 10)
	return value, nil
}

// Decr 自减
func (s *Store) Decr(key string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		s.data[key] = &Entry{Value: "-1", Type: TypeString}
		return -1, nil
	}

	if entry.Type != TypeString {
		return 0, fmt.Errorf("value is not a string")
	}

	value, err := strconv.ParseInt(entry.Value.(string), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("value is not an integer")
	}

	value--
	entry.Value = strconv.FormatInt(value, 10)
	return value, nil
}

// Size 返回键数量
func (s *Store) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// FlushDB 清空数据库
func (s *Store) FlushDB() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]*Entry)
}
`,
			Desc: "数据存储实现",
		},
		{
			Path: "README.md",
			Template: `# {{.ProjectName}}

简化版 Redis 内存数据库，用于学习 Redis 核心技术。

## 学习要点

- **TCP 服务器**: 网络编程和并发处理
- **RESP 协议**: Redis 通信协议解析
- **数据结构**: String、List、Hash 实现
- **过期机制**: TTL 和后台清理

## 支持的命令

### 字符串
- ` + "`SET key value`" + ` - 设置值
- ` + "`GET key`" + ` - 获取值
- ` + "`INCR key`" + ` - 自增
- ` + "`DECR key`" + ` - 自减

### 列表
- ` + "`LPUSH key value...`" + ` - 左侧插入
- ` + "`RPUSH key value...`" + ` - 右侧插入
- ` + "`LPOP key`" + ` - 左侧弹出
- ` + "`RPOP key`" + ` - 右侧弹出
- ` + "`LRANGE key start stop`" + ` - 获取范围

### 哈希
- ` + "`HSET key field value`" + ` - 设置字段
- ` + "`HGET key field`" + ` - 获取字段
- ` + "`HGETALL key`" + ` - 获取所有

### 通用
- ` + "`DEL key...`" + ` - 删除键
- ` + "`EXISTS key...`" + ` - 检查存在
- ` + "`EXPIRE key seconds`" + ` - 设置过期
- ` + "`TTL key`" + ` - 获取剩余时间
- ` + "`KEYS pattern`" + ` - 查找键
- ` + "`PING`" + ` - 测试连接
- ` + "`DBSIZE`" + ` - 键数量
- ` + "`FLUSHDB`" + ` - 清空数据库

## 使用方法

` + "```bash" + `
# 编译
go build -o mini-redis ./cmd/mini-redis

# 启动服务
./mini-redis --port 6379

# 使用 redis-cli 连接
redis-cli -p 6379
> SET hello world
OK
> GET hello
"world"
` + "```" + `

## 项目结构

` + "```" + `
{{.ProjectName}}/
├── cmd/mini-redis/      # 服务器入口
├── internal/
│   ├── server/          # TCP 服务器
│   ├── protocol/        # RESP 协议
│   └── storage/         # 数据存储
└── go.mod
` + "```" + `

## 扩展练习

1. 实现发布订阅 (PUB/SUB)
2. 添加 RDB 持久化
3. 实现集群模式
4. 添加 Lua 脚本支持

## 参考资料

- [Redis Protocol](https://redis.io/docs/reference/protocol-spec/)
- [Redis Commands](https://redis.io/commands/)
`,
			Desc: "项目说明文档",
		},
	},
}
