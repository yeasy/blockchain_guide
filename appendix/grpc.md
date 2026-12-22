## ProtoBuf 与 gRPC

[Protocol Buffers](https://protobuf.dev/)（ProtoBuf）是 Google 开源的结构化数据序列化机制。用户在 `.proto` 文件中用它的接口描述语言（[Interface Definition Language，IDL](https://en.wikipedia.org/wiki/Interface_description_language)）定义数据结构，再用编译器 [protoc](https://github.com/protocolbuffers/protobuf) 生成 C++、Java、Python、C#、Go 等语言的代码。Apache [Thrift](https://thrift.apache.org/) 与之类似。

[gRPC](https://github.com/grpc/grpc) 是 Google 开源的远程过程调用（RPC）框架，现由云原生计算基金会（CNCF）托管。它基于 HTTP/2 通信，支持主流编程语言，默认使用 ProtoBuf 定义接口和编码消息。

两者可以单独使用，也常配合使用：先在 `.proto` 文件中定义 RPC 接口，再由 protoc 调用 gRPC 插件，生成客户端和服务端的接口代码。

### ProtoBuf

`.proto` 文件中最主要的两种声明是 `message` 和 `service`。`message` 定义数据结构，字段可以是字符串、数值、其他 message 等类型，也可以用 `repeated` 表示列表，用 `map` 表示映射。`service` 定义一组 RPC 方法，每个方法接受一种 message，返回一种 message。

字段后面的数字是字段编号，在二进制编码中用来标识该字段，投入使用后不应更改。编号 1~15 的字段标识只占 1 字节，适合分配给最常用的字段。

在 proto3 中，未加标签的字符串、数值等字段无法区分“未设置”和“设为默认值”。需要区分时，应加上 `optional`。完整语法参见 [proto3 语言指南](https://protobuf.dev/programming-guides/proto3/)。较新的 [Editions](https://protobuf.dev/editions/overview/) 机制用 `edition` 声明取代 `syntax = "proto2"` 和 `syntax = "proto3"`，两种格式的二进制编码相同。

以下示例改编自 gRPC 官方的 [helloworld](https://github.com/grpc/grpc-go/tree/master/examples/helloworld)。先创建 Go 模块 `hello`（`go mod init hello`），并在模块根目录下创建 `hello.proto`：

```protobuf
syntax = "proto3";

package helloworld;

option go_package = "hello/helloworld";

// The greeting service definition.
service Greeter {
  // Sends a greeting
  rpc SayHello (HelloRequest) returns (HelloReply) {}
}

// The request message containing the user's name.
message HelloRequest {
  string name = 1;
}

// The response message containing the greetings
message HelloReply {
  string message = 1;
}
```

其中，`go_package` 指定所生成 Go 代码的导入路径。

protoc 用 `--<语言>_out` 参数指定目标语言和输出目录，例如 Python 为 `--python_out=OUT_DIR`。Go 的代码生成器以独立插件的形式提供，需要另行安装：

```sh
$ go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
$ go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

插件默认安装在 `$(go env GOPATH)/bin` 目录下，该目录必须在 `PATH` 中，protoc 才能找到它们。

之后运行以下命令，生成 `helloworld/hello.pb.go`：

```sh
$ protoc --go_out=. --go_opt=module=hello hello.proto
```

`module=hello` 表示去掉导入路径中的模块名前缀，使代码直接生成到当前模块内的相应目录。

*注：旧的 Go 库 `github.com/golang/protobuf` 已由 `google.golang.org/protobuf` 取代，新项目应使用后者。*

ProtoBuf 库提供 `Marshal` 和 `Unmarshal` 方法，用于序列化和反序列化。与 XML 等文本格式相比，ProtoBuf 的二进制编码通常更紧凑，解析也更快，具体差距取决于数据结构和实现，应以实测为准。

### gRPC

gRPC 在服务端运行 gRPC Server，在客户端提供存根（stub）。客户端通过存根以同步或异步方式调用服务端的方法。双方使用基于 HTTP/2 的 [gRPC 协议](https://github.com/grpc/grpc/blob/master/doc/PROTOCOL-HTTP2.md)通信。除了一次请求对应一次响应，gRPC 还支持客户端流、服务端流和双向流，并保证单次调用内的消息有序。

各语言运行时库的安装方法，参见 [gRPC 官方文档](https://grpc.io/docs/)中对应语言的快速入门，例如 [Go 快速入门](https://grpc.io/docs/languages/go/quickstart/)。

对于前面的 `hello.proto`，生成代码时同时启用两个插件：

```sh
$ protoc --go_out=. --go_opt=module=hello \
    --go-grpc_out=. --go-grpc_opt=module=hello \
    hello.proto
```

执行后，`helloworld` 目录下会生成 `hello.pb.go` 和 `hello_grpc.pb.go` 两个文件，前者包含消息类型，后者包含客户端和服务端的接口代码。

*注：旧的写法 `--go_out=plugins=grpc:.` 已不再受支持。*

#### 实现服务端代码

`hello_grpc.pb.go` 中与服务端相关的主要代码如下（节选）。生成的文件不应手工修改。

```go
type GreeterServer interface {
	// Sends a greeting
	SayHello(context.Context, *HelloRequest) (*HelloReply, error)
	mustEmbedUnimplementedGreeterServer()
}

func RegisterGreeterServer(s grpc.ServiceRegistrar, srv GreeterServer) {
	// ...
	s.RegisterService(&Greeter_ServiceDesc, srv)
}
```

用户需要实现 `GreeterServer` 接口，并嵌入 `UnimplementedGreeterServer`，这样以后服务增加新方法时，已有代码仍能编译。启动服务的过程依次为监听端口、创建 gRPC 服务端、注册服务和开始处理请求。

将以下代码保存为 `server/main.go`：

```go
package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "hello/helloworld"
)

const port = ":50051"

type server struct {
	pb.UnimplementedGreeterServer
}

// SayHello 实现 GreeterServer 接口中的方法
func (s *server) SayHello(_ context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Received: %v", in.GetName())
	return &pb.HelloReply{Message: "Hello " + in.GetName()}, nil
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
```

下载依赖，然后启动服务端：

```bash
$ go mod tidy
$ go run ./server
2026/12/22 10:00:00 server listening at [::]:50051
```

#### 编写客户端代码

`hello_grpc.pb.go` 中与客户端相关的主要代码如下（节选）。

```go
type GreeterClient interface {
	// Sends a greeting
	SayHello(ctx context.Context, in *HelloRequest, opts ...grpc.CallOption) (*HelloReply, error)
}

type greeterClient struct {
	cc grpc.ClientConnInterface
}

func NewGreeterClient(cc grpc.ClientConnInterface) GreeterClient {
	return &greeterClient{cc}
}

func (c *greeterClient) SayHello(ctx context.Context, in *HelloRequest, opts ...grpc.CallOption) (*HelloReply, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(HelloReply)
	err := c.cc.Invoke(ctx, Greeter_SayHello_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
```

客户端先创建连接，再创建存根，然后像调用本地方法一样发起请求。将以下代码保存为 `client/main.go`：

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "hello/helloworld"
)

const (
	address     = "localhost:50051"
	defaultName = "world"
)

func main() {
	// 示例未启用 TLS，生产环境应配置传输凭据
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewGreeterClient(conn)

	// 可以通过命令行参数指定名称
	name := defaultName
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	// 通过上下文设置调用的超时时间
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	log.Printf("Greeting: %s", r.GetMessage())
}
```

在另一个终端中运行客户端，即可看到服务端返回的消息：

```bash
$ go run ./client
2026/12/22 10:00:05 Greeting: Hello world
```
