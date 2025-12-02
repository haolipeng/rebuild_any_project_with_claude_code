package generator

// MiniRPCTemplate mini-rpc 项目模板
var MiniRPCTemplate = ProjectTemplate{
	ID:            "mini-rpc",
	Name:          "Mini RPC",
	Description:   "简化版 RPC 框架，类似 gRPC",
	RequiredTechs: []string{"rpc", "codec", "network"},
	Directories: []string{
		"cmd/server",
		"cmd/client",
		"codec",
		"server",
		"client",
		"service",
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
			Path: "codec/codec.go",
			Template: `package codec

import (
	"bufio"
	"encoding/gob"
	"encoding/json"
	"io"
)

// Header RPC 消息头
type Header struct {
	ServiceMethod string // 服务名.方法名
	Seq           uint64 // 请求序号
	Error         string // 错误信息
}

// Codec 编解码器接口
type Codec interface {
	io.Closer
	ReadHeader(*Header) error
	ReadBody(interface{}) error
	Write(*Header, interface{}) error
}

// Type 编解码器类型
type Type string

const (
	GobType  Type = "application/gob"
	JsonType Type = "application/json"
)

// NewCodecFunc 编解码器构造函数
type NewCodecFunc func(io.ReadWriteCloser) Codec

// NewCodecFuncMap 编解码器映射
var NewCodecFuncMap = map[Type]NewCodecFunc{
	GobType:  NewGobCodec,
	JsonType: NewJsonCodec,
}

// GobCodec Gob 编解码器
type GobCodec struct {
	conn io.ReadWriteCloser
	buf  *bufio.Writer
	dec  *gob.Decoder
	enc  *gob.Encoder
}

// NewGobCodec 创建 Gob 编解码器
func NewGobCodec(conn io.ReadWriteCloser) Codec {
	buf := bufio.NewWriter(conn)
	return &GobCodec{
		conn: conn,
		buf:  buf,
		dec:  gob.NewDecoder(conn),
		enc:  gob.NewEncoder(buf),
	}
}

func (c *GobCodec) ReadHeader(h *Header) error {
	return c.dec.Decode(h)
}

func (c *GobCodec) ReadBody(body interface{}) error {
	return c.dec.Decode(body)
}

func (c *GobCodec) Write(h *Header, body interface{}) error {
	defer c.buf.Flush()
	if err := c.enc.Encode(h); err != nil {
		return err
	}
	return c.enc.Encode(body)
}

func (c *GobCodec) Close() error {
	return c.conn.Close()
}

// JsonCodec JSON 编解码器
type JsonCodec struct {
	conn io.ReadWriteCloser
	buf  *bufio.Writer
	dec  *json.Decoder
	enc  *json.Encoder
}

// NewJsonCodec 创建 JSON 编解码器
func NewJsonCodec(conn io.ReadWriteCloser) Codec {
	buf := bufio.NewWriter(conn)
	return &JsonCodec{
		conn: conn,
		buf:  buf,
		dec:  json.NewDecoder(conn),
		enc:  json.NewEncoder(buf),
	}
}

func (c *JsonCodec) ReadHeader(h *Header) error {
	return c.dec.Decode(h)
}

func (c *JsonCodec) ReadBody(body interface{}) error {
	return c.dec.Decode(body)
}

func (c *JsonCodec) Write(h *Header, body interface{}) error {
	defer c.buf.Flush()
	if err := c.enc.Encode(h); err != nil {
		return err
	}
	return c.enc.Encode(body)
}

func (c *JsonCodec) Close() error {
	return c.conn.Close()
}
`,
			Desc: "编解码器实现",
		},
		{
			Path: "server/server.go",
			Template: `package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"reflect"
	"strings"
	"sync"

	"{{.ProjectName}}/codec"
)

// MagicNumber 魔数，标识协议
const MagicNumber = 0x3bef5c

// Option 协议选项
type Option struct {
	MagicNumber int        // 魔数
	CodecType   codec.Type // 编解码类型
}

// DefaultOption 默认选项
var DefaultOption = &Option{
	MagicNumber: MagicNumber,
	CodecType:   codec.GobType,
}

// Server RPC 服务器
type Server struct {
	serviceMap sync.Map
}

// New 创建服务器
func New() *Server {
	return &Server{}
}

// DefaultServer 默认服务器实例
var DefaultServer = New()

// Register 注册服务
func (s *Server) Register(rcvr interface{}) error {
	svc := newService(rcvr)
	if _, loaded := s.serviceMap.LoadOrStore(svc.name, svc); loaded {
		return fmt.Errorf("rpc: service already defined: %s", svc.name)
	}
	return nil
}

// findService 查找服务
func (s *Server) findService(serviceMethod string) (*service, *methodType, error) {
	dot := strings.LastIndex(serviceMethod, ".")
	if dot < 0 {
		return nil, nil, fmt.Errorf("rpc: service/method malformed: %s", serviceMethod)
	}

	serviceName := serviceMethod[:dot]
	methodName := serviceMethod[dot+1:]

	svc, ok := s.serviceMap.Load(serviceName)
	if !ok {
		return nil, nil, fmt.Errorf("rpc: service not found: %s", serviceName)
	}

	mtype := svc.(*service).method[methodName]
	if mtype == nil {
		return nil, nil, fmt.Errorf("rpc: method not found: %s", methodName)
	}

	return svc.(*service), mtype, nil
}

// Accept 接受连接
func (s *Server) Accept(lis net.Listener) {
	for {
		conn, err := lis.Accept()
		if err != nil {
			log.Println("rpc: accept error:", err)
			return
		}
		go s.ServeConn(conn)
	}
}

// ServeConn 处理连接
func (s *Server) ServeConn(conn io.ReadWriteCloser) {
	defer conn.Close()

	// 读取 Option
	var opt Option
	if err := json.NewDecoder(conn).Decode(&opt); err != nil {
		log.Println("rpc: options error:", err)
		return
	}

	if opt.MagicNumber != MagicNumber {
		log.Printf("rpc: invalid magic number %x", opt.MagicNumber)
		return
	}

	// 获取编解码器
	f := codec.NewCodecFuncMap[opt.CodecType]
	if f == nil {
		log.Printf("rpc: invalid codec type %s", opt.CodecType)
		return
	}

	s.serveCodec(f(conn))
}

// serveCodec 使用编解码器处理请求
func (s *Server) serveCodec(cc codec.Codec) {
	sending := new(sync.Mutex)
	wg := new(sync.WaitGroup)

	for {
		req, err := s.readRequest(cc)
		if err != nil {
			if req == nil {
				break
			}
			req.h.Error = err.Error()
			s.sendResponse(cc, req.h, nil, sending)
			continue
		}
		wg.Add(1)
		go s.handleRequest(cc, req, sending, wg)
	}
	wg.Wait()
	cc.Close()
}

// request 请求结构
type request struct {
	h      *codec.Header
	argv   reflect.Value
	replyv reflect.Value
	mtype  *methodType
	svc    *service
}

// readRequest 读取请求
func (s *Server) readRequest(cc codec.Codec) (*request, error) {
	h := new(codec.Header)
	if err := cc.ReadHeader(h); err != nil {
		if err != io.EOF && err != io.ErrUnexpectedEOF {
			log.Println("rpc: read header error:", err)
		}
		return nil, err
	}

	req := &request{h: h}
	svc, mtype, err := s.findService(h.ServiceMethod)
	if err != nil {
		return req, err
	}
	req.svc = svc
	req.mtype = mtype
	req.argv = mtype.newArgv()
	req.replyv = mtype.newReplyv()

	argvi := req.argv.Interface()
	if req.argv.Type().Kind() != reflect.Ptr {
		argvi = req.argv.Addr().Interface()
	}
	if err := cc.ReadBody(argvi); err != nil {
		log.Println("rpc: read body error:", err)
		return req, err
	}

	return req, nil
}

// handleRequest 处理请求
func (s *Server) handleRequest(cc codec.Codec, req *request, sending *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	err := req.svc.call(req.mtype, req.argv, req.replyv)
	if err != nil {
		req.h.Error = err.Error()
		s.sendResponse(cc, req.h, nil, sending)
		return
	}
	s.sendResponse(cc, req.h, req.replyv.Interface(), sending)
}

// sendResponse 发送响应
func (s *Server) sendResponse(cc codec.Codec, h *codec.Header, body interface{}, sending *sync.Mutex) {
	sending.Lock()
	defer sending.Unlock()
	if err := cc.Write(h, body); err != nil {
		log.Println("rpc: write response error:", err)
	}
}

// Register 注册服务到默认服务器
func Register(rcvr interface{}) error {
	return DefaultServer.Register(rcvr)
}

// Accept 在默认服务器上接受连接
func Accept(lis net.Listener) {
	DefaultServer.Accept(lis)
}
`,
			Desc: "RPC 服务器",
		},
		{
			Path: "server/service.go",
			Template: `package server

import (
	"go/ast"
	"log"
	"reflect"
	"sync/atomic"
)

// methodType 方法类型
type methodType struct {
	method    reflect.Method
	ArgType   reflect.Type
	ReplyType reflect.Type
	numCalls  uint64
}

func (m *methodType) NumCalls() uint64 {
	return atomic.LoadUint64(&m.numCalls)
}

func (m *methodType) newArgv() reflect.Value {
	var argv reflect.Value
	if m.ArgType.Kind() == reflect.Ptr {
		argv = reflect.New(m.ArgType.Elem())
	} else {
		argv = reflect.New(m.ArgType).Elem()
	}
	return argv
}

func (m *methodType) newReplyv() reflect.Value {
	replyv := reflect.New(m.ReplyType.Elem())
	switch m.ReplyType.Elem().Kind() {
	case reflect.Map:
		replyv.Elem().Set(reflect.MakeMap(m.ReplyType.Elem()))
	case reflect.Slice:
		replyv.Elem().Set(reflect.MakeSlice(m.ReplyType.Elem(), 0, 0))
	}
	return replyv
}

// service 服务
type service struct {
	name   string
	typ    reflect.Type
	rcvr   reflect.Value
	method map[string]*methodType
}

// newService 创建服务
func newService(rcvr interface{}) *service {
	s := new(service)
	s.rcvr = reflect.ValueOf(rcvr)
	s.typ = reflect.TypeOf(rcvr)
	s.name = reflect.Indirect(s.rcvr).Type().Name()
	if !ast.IsExported(s.name) {
		log.Fatalf("rpc: %s is not a valid service name", s.name)
	}
	s.registerMethods()
	return s
}

// registerMethods 注册方法
func (s *service) registerMethods() {
	s.method = make(map[string]*methodType)
	for i := 0; i < s.typ.NumMethod(); i++ {
		method := s.typ.Method(i)
		mType := method.Type

		// 验证方法签名: func (t *T) Method(arg T1, reply *T2) error
		if mType.NumIn() != 3 || mType.NumOut() != 1 {
			continue
		}
		if mType.Out(0) != reflect.TypeOf((*error)(nil)).Elem() {
			continue
		}

		argType, replyType := mType.In(1), mType.In(2)
		if !isExportedOrBuiltinType(argType) || !isExportedOrBuiltinType(replyType) {
			continue
		}

		s.method[method.Name] = &methodType{
			method:    method,
			ArgType:   argType,
			ReplyType: replyType,
		}
		log.Printf("rpc: register %s.%s\n", s.name, method.Name)
	}
}

// isExportedOrBuiltinType 检查类型是否可导出或内置
func isExportedOrBuiltinType(t reflect.Type) bool {
	return ast.IsExported(t.Name()) || t.PkgPath() == ""
}

// call 调用方法
func (s *service) call(m *methodType, argv, replyv reflect.Value) error {
	atomic.AddUint64(&m.numCalls, 1)
	f := m.method.Func
	returnValues := f.Call([]reflect.Value{s.rcvr, argv, replyv})
	if errInter := returnValues[0].Interface(); errInter != nil {
		return errInter.(error)
	}
	return nil
}
`,
			Desc: "服务注册和调用",
		},
		{
			Path: "client/client.go",
			Template: `package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"

	"{{.ProjectName}}/codec"
	"{{.ProjectName}}/server"
)

// Call 表示一次 RPC 调用
type Call struct {
	Seq           uint64      // 请求序号
	ServiceMethod string      // 服务名.方法名
	Args          interface{} // 参数
	Reply         interface{} // 返回值
	Error         error       // 错误
	Done          chan *Call  // 完成通知
}

func (call *Call) done() {
	call.Done <- call
}

// Client RPC 客户端
type Client struct {
	cc       codec.Codec
	opt      *server.Option
	sending  sync.Mutex
	header   codec.Header
	mu       sync.Mutex
	seq      uint64
	pending  map[uint64]*Call
	closing  bool
	shutdown bool
}

// Close 关闭客户端
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing {
		return errors.New("rpc: client already closed")
	}
	c.closing = true
	return c.cc.Close()
}

// IsAvailable 检查客户端是否可用
func (c *Client) IsAvailable() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.shutdown && !c.closing
}

// registerCall 注册调用
func (c *Client) registerCall(call *Call) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing || c.shutdown {
		return 0, errors.New("rpc: client is shut down")
	}
	call.Seq = c.seq
	c.pending[call.Seq] = call
	c.seq++
	return call.Seq, nil
}

// removeCall 移除调用
func (c *Client) removeCall(seq uint64) *Call {
	c.mu.Lock()
	defer c.mu.Unlock()
	call := c.pending[seq]
	delete(c.pending, seq)
	return call
}

// terminateCalls 终止所有调用
func (c *Client) terminateCalls(err error) {
	c.sending.Lock()
	defer c.sending.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.shutdown = true
	for _, call := range c.pending {
		call.Error = err
		call.done()
	}
}

// receive 接收响应
func (c *Client) receive() {
	var err error
	for err == nil {
		var h codec.Header
		if err = c.cc.ReadHeader(&h); err != nil {
			break
		}
		call := c.removeCall(h.Seq)
		switch {
		case call == nil:
			err = c.cc.ReadBody(nil)
		case h.Error != "":
			call.Error = fmt.Errorf(h.Error)
			err = c.cc.ReadBody(nil)
			call.done()
		default:
			err = c.cc.ReadBody(call.Reply)
			if err != nil {
				call.Error = errors.New("rpc: reading body: " + err.Error())
			}
			call.done()
		}
	}
	c.terminateCalls(err)
}

// send 发送请求
func (c *Client) send(call *Call) {
	c.sending.Lock()
	defer c.sending.Unlock()

	seq, err := c.registerCall(call)
	if err != nil {
		call.Error = err
		call.done()
		return
	}

	c.header.ServiceMethod = call.ServiceMethod
	c.header.Seq = seq
	c.header.Error = ""

	if err := c.cc.Write(&c.header, call.Args); err != nil {
		call := c.removeCall(seq)
		if call != nil {
			call.Error = err
			call.done()
		}
	}
}

// Go 异步调用
func (c *Client) Go(serviceMethod string, args, reply interface{}, done chan *Call) *Call {
	if done == nil {
		done = make(chan *Call, 10)
	} else if cap(done) == 0 {
		log.Panic("rpc: done channel is unbuffered")
	}
	call := &Call{
		ServiceMethod: serviceMethod,
		Args:          args,
		Reply:         reply,
		Done:          done,
	}
	c.send(call)
	return call
}

// Call 同步调用
func (c *Client) Call(serviceMethod string, args, reply interface{}) error {
	call := <-c.Go(serviceMethod, args, reply, make(chan *Call, 1)).Done
	return call.Error
}

// NewClient 创建客户端
func NewClient(conn net.Conn, opt *server.Option) (*Client, error) {
	f := codec.NewCodecFuncMap[opt.CodecType]
	if f == nil {
		err := fmt.Errorf("rpc: invalid codec type %s", opt.CodecType)
		log.Println(err)
		return nil, err
	}

	// 发送 Option
	if err := json.NewEncoder(conn).Encode(opt); err != nil {
		log.Println("rpc: options error:", err)
		conn.Close()
		return nil, err
	}

	return newClientCodec(f(conn), opt), nil
}

func newClientCodec(cc codec.Codec, opt *server.Option) *Client {
	client := &Client{
		seq:     1,
		cc:      cc,
		opt:     opt,
		pending: make(map[uint64]*Call),
	}
	go client.receive()
	return client
}

// Dial 连接到服务器
func Dial(network, address string, opts ...*server.Option) (*Client, error) {
	opt := server.DefaultOption
	if len(opts) > 0 && opts[0] != nil {
		opt = opts[0]
	}

	conn, err := net.Dial(network, address)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			conn.Close()
		}
	}()

	return NewClient(conn, opt)
}

// DialWithTimeout 带超时的连接
func DialWithTimeout(network, address string, opts ...*server.Option) (*Client, error) {
	return Dial(network, address, opts...)
}

var _ io.Closer = (*Client)(nil)
`,
			Desc: "RPC 客户端",
		},
		{
			Path: "service/arith.go",
			Template: `package service

import "errors"

// Args 计算参数
type Args struct {
	A, B int
}

// Arith 算术服务
type Arith int

// Add 加法
func (t *Arith) Add(args Args, reply *int) error {
	*reply = args.A + args.B
	return nil
}

// Mul 乘法
func (t *Arith) Mul(args Args, reply *int) error {
	*reply = args.A * args.B
	return nil
}

// Div 除法
func (t *Arith) Div(args Args, reply *int) error {
	if args.B == 0 {
		return errors.New("divide by zero")
	}
	*reply = args.A / args.B
	return nil
}
`,
			Desc: "示例服务",
		},
		{
			Path: "cmd/server/main.go",
			Template: `package main

import (
	"fmt"
	"log"
	"net"

	"{{.ProjectName}}/server"
	"{{.ProjectName}}/service"
)

func main() {
	// 注册服务
	arith := new(service.Arith)
	if err := server.Register(arith); err != nil {
		log.Fatal(err)
	}

	// 监听端口
	addr := ":9999"
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Mini RPC server listening on %s\n", addr)
	server.Accept(lis)
}
`,
			Desc: "服务器示例",
		},
		{
			Path: "cmd/client/main.go",
			Template: `package main

import (
	"fmt"
	"log"
	"sync"

	"{{.ProjectName}}/client"
	"{{.ProjectName}}/service"
)

func main() {
	// 连接服务器
	c, err := client.Dial("tcp", "localhost:9999")
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	// 同步调用
	args := &service.Args{A: 10, B: 3}
	var reply int

	err = c.Call("Arith.Add", args, &reply)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Arith.Add(%d, %d) = %d\n", args.A, args.B, reply)

	err = c.Call("Arith.Mul", args, &reply)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Arith.Mul(%d, %d) = %d\n", args.A, args.B, reply)

	err = c.Call("Arith.Div", args, &reply)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Arith.Div(%d, %d) = %d\n", args.A, args.B, reply)

	// 异步调用
	fmt.Println("\nAsync calls:")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			args := &service.Args{A: i, B: i + 1}
			var reply int
			if err := c.Call("Arith.Add", args, &reply); err != nil {
				log.Printf("call error: %v", err)
				return
			}
			fmt.Printf("Arith.Add(%d, %d) = %d\n", args.A, args.B, reply)
		}(i)
	}
	wg.Wait()
}
`,
			Desc: "客户端示例",
		},
		{
			Path: "README.md",
			Template: `# {{.ProjectName}}

简化版 RPC 框架，用于学习 RPC 核心技术。

## 学习要点

- **编解码**: Gob/JSON 序列化
- **服务注册**: 反射实现方法调用
- **网络通信**: TCP 连接复用
- **并发处理**: 异步调用和回调

## 协议设计

` + "```" + `
| Option (JSON) | Header1 | Body1 | Header2 | Body2 | ...
` + "```" + `

- Option: 协议选项 (魔数、编解码类型)
- Header: 消息头 (服务方法、序号、错误)
- Body: 消息体 (参数或返回值)

## 使用方法

### 定义服务

` + "```go" + `
type Args struct {
    A, B int
}

type Arith int

func (t *Arith) Add(args Args, reply *int) error {
    *reply = args.A + args.B
    return nil
}
` + "```" + `

### 服务端

` + "```go" + `
arith := new(Arith)
server.Register(arith)

lis, _ := net.Listen("tcp", ":9999")
server.Accept(lis)
` + "```" + `

### 客户端

` + "```go" + `
c, _ := client.Dial("tcp", "localhost:9999")
defer c.Close()

args := &Args{A: 10, B: 3}
var reply int
c.Call("Arith.Add", args, &reply)
fmt.Println(reply) // 13
` + "```" + `

## 功能特性

- [x] 服务注册和发现
- [x] 同步/异步调用
- [x] 多编解码支持 (Gob/JSON)
- [ ] 超时控制 (待实现)
- [ ] 负载均衡 (待实现)
- [ ] 服务注册中心 (待实现)

## 运行示例

` + "```bash" + `
# 启动服务器
go run cmd/server/main.go

# 运行客户端
go run cmd/client/main.go
` + "```" + `

## 扩展练习

1. 添加超时控制
2. 实现连接池
3. 添加服务发现功能
4. 实现负载均衡策略

## 参考资料

- [net/rpc](https://golang.org/pkg/net/rpc/)
- [gRPC](https://grpc.io/)
- [7days-golang RPC](https://geektutu.com/post/geerpc.html)
`,
			Desc: "项目说明文档",
		},
	},
}
