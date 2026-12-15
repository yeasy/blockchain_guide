## ProtoBuf and gRPC

[ProtoBuf](https://github.com/protocolbuffers/protobuf) is an [interface definition language (IDL)](https://en.wikipedia.org/wiki/Interface_description_language) similar to Apache [Thrift](https://thrift.apache.org/).

The primary tool for working with ProtoBuf is [protoc](https://github.com/protocolbuffers/protobuf), a compiler written in C++.

Once you write a `.proto` file, you can use protoc to generate interface code in a variety of languages, including C++, Java, Python, C#, and Go. The generated code can include or omit gRPC support.

[gRPC](https://github.com/grpc/grpc) is an open-source RPC framework and library from Google that supports all major programming languages. It uses HTTP/2 as its transport protocol, making it well suited to Internet applications. gRPC was designed to work with ProtoBuf.

The two technologies address different problems. You can use them together or independently.

A typical workflow combines the two. Define the RPC interfaces in a `.proto` file, then use protoc with the gRPC plugin to generate client and server interface code from that file.

### ProtoBuf

The main tools and libraries you need are:

* Compiler: [protoc](https://github.com/protocolbuffers/protobuf), plus any language plugins that the official distribution omits.
* Runtime: the protobuf library for each language. Installation sources vary by language.

The syntax resembles C++. See the ProtoBuf language specification at https://protobuf.dev/programming-guides/proto3/.

The two key declarations are `message` and `service`. A `message` defines a data structure whose fields can hold strings, numbers, arrays, dictionaries, and other types. A `service` defines an RPC interface. The number after each field identifies it in the binary encoding. Field numbers 1–15 take fewer bytes to encode, so use them for frequently populated fields. ProtoBuf also supports imports.

All fields are optional by default. The `repeated` keyword denotes an array. A typical `rpc` method in a `service` takes a single message as an argument and returns a single message.

The following example comes from the official documentation:

```protobuf
syntax = "proto3";

package helloworld;

option go_package = "./helloworld";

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

The key compiler option specifies the output language and directory. For Python, use `--python_out=OUT_DIR`.

For languages that protoc does not support out of the box, install the corresponding plugin. For example, to install the Go plugins, run:

```sh
$ go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
$ go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

*Note: The old import path `github.com/golang/protobuf` has moved to `google.golang.org/protobuf`. New projects should use the new path.*

Then run `protoc --go_out=./ ./hello.proto` to invoke the `protoc-gen-go` plugin and generate hello.pb.go.

ProtoBuf provides `Marshal/Unmarshal` methods to serialize and deserialize data structures. Compared with text formats such as XML, ProtoBuf's binary encoding is typically more compact and faster to parse. The size and speed differences depend on the data structures and implementation, so benchmark your own workload.

### gRPC

The main tools and libraries are:

* Runtime libraries: installation methods vary by language. See the [official gRPC documentation](https://grpc.io/docs/) and the quickstart for your language, such as the [Go quickstart](https://grpc.io/docs/languages/go/quickstart/). Package managers for all major languages support gRPC.
* protoc, the gRPC plugin, and other plugins: these compile .proto files when you use ProtoBuf as the IDL.

Like other RPC frameworks, gRPC provides a server on the server side and a stub on the client side. Typically, the client sends a request to invoke a server method synchronously or asynchronously. The client and server communicate over the HTTP/2-based [gRPC protocol](https://github.com/grpc/grpc/blob/master/doc/PROTOCOL-HTTP2.md). The protocol is lightweight, performs well, and supports bidirectional streaming that preserves message order.

When using ProtoBuf as the IDL, define a `service` and generate the client and server code. Implement the methods in the generated server interface, then use the generated client code to send requests to the server. For a complete example, see [https://github.com/grpc/grpc-go/blob/master/examples/helloworld](https://github.com/grpc/grpc-go/blob/master/examples/helloworld/).

To compile the proto file above, include the gRPC plugin in the command:

```sh
$ protoc --go_out=. --go-grpc_out=. hello.proto
```

*Note: The old `--go_out=plugins=grpc` option is deprecated. The new approach uses a separate `protoc-gen-go-grpc` plugin and requires both `--go_out` and `--go-grpc_out`.*

The command generates .pb.go and _grpc.pb.go files containing the message structure definitions and gRPC service interface code, respectively.

For more on how gRPC works, see the [official documentation at https://grpc.io/docs/](https://grpc.io/docs/).

#### Implementing the Server

The following excerpt shows the key server code in the generated _grpc.pb.go file. It defines the GreeterServer interface. You can modify an existing implementation or write your own.

```go
type GreeterServer interface {
    SayHello(context.Context, *HelloRequest) (*HelloReply, error)
    mustEmbedUnimplementedGreeterServer()
}

func RegisterGreeterServer(s grpc.ServiceRegistrar, srv GreeterServer) {
    s.RegisterService(&Greeter_ServiceDesc, srv)
}
```

You must implement the server interface yourself, as shown below.

Creating and starting a gRPC service involves four key steps:

* Create a listening socket with `lis, err := net.Listen("tcp", port)`.
* Create the server with `grpc.NewServer()`.
* Register the service with `pb.RegisterGreeterServer()`.
* Start the server with `s.Serve(lis)`.

```go
package main

import (
    "context"
    "fmt"
    "log"
    "net"

    "google.golang.org/grpc"
    pb "hello/hello"
    )

const (
    port = ":50051"
)

type server struct {
    pb.UnimplementedGreeterServer
}

// Implement the method in the server interface.
func (s *server) SayHello(ctx context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
    log.Printf("Received: %v\n", in.GetName())
    return &pb.HelloReply{Message: "Hello " + in.GetName()}, nil
}

// Create a listening socket, create the gRPC server, register the service, and start the server.
func main() {
    lis, err := net.Listen("tcp", port)
    if err != nil {
            log.Fatalf("failed to listen: %v", err)
    }
    s := grpc.NewServer()
    pb.RegisterGreeterServer(s, &server{})
    fmt.Printf("Starting listen on port: %s", port)
    if err := s.Serve(lis); err != nil {
            log.Fatalf("failed to serve: %v", err)
    }
}
```

Compile and start the server.

```bash
$ go run server/server.go
Starting listen on port: :50051
```

#### Generating the Client Code

The following excerpt from the generated Go file defines and implements the GreeterClient interface. You can call its methods directly through gRPC.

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
    out := new(HelloReply)
    err := c.cc.Invoke(ctx, "/helloworld.Greeter/SayHello", in, out, opts...)
    if err != nil {
        return nil, err
    }
    return out, nil
}
```

To call an interface method directly, create a connection, create the client, and invoke the method.

```go
package main

import (
    "context"
    "log"
    "os"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    pb "hello/hello"
)

const (
    address     = "localhost:50051"
    defaultName = "world"
)

func main() {
    // Create a client connection. RPC calls use the context deadline below.
    conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
            log.Fatalf("did not connect: %v", err)
    }
    defer conn.Close()
    c := pb.NewGreeterClient(conn)

    // Contact the server and print out its response.
    name := defaultName
    if len(os.Args) > 1 {
            name = os.Args[1]
    }
    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()
    r, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
    if err != nil {
            log.Fatalf("could not greet: %v", err)
    }
    log.Printf("Greeting: %s", r.GetMessage())
}
```

Compile and start the client to see the message returned by the server.

```bash
$ go run client/client.go
Greeting: Hello world
```
