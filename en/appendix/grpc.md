## Protocol Buffers and gRPC

[Protocol Buffers](https://protobuf.dev/) (ProtoBuf) is an open-source mechanism from Google for serializing structured data. You define data structures in a `.proto` file using its [interface definition language (IDL)](https://en.wikipedia.org/wiki/Interface_description_language), then use the [protoc](https://github.com/protocolbuffers/protobuf) compiler to generate code in languages such as C++, Java, Python, C#, and Go. Apache [Thrift](https://thrift.apache.org/) is similar.

[gRPC](https://github.com/grpc/grpc) is an open-source remote procedure call (RPC) framework created by Google and now hosted by the Cloud Native Computing Foundation (CNCF). It communicates over HTTP/2, supports all major programming languages, and by default uses ProtoBuf to define interfaces and encode messages.

You can use either one alone, but they are often used together. You define the RPC interfaces in a `.proto` file, and protoc calls the gRPC plugin to generate interface code for the client and server.

### ProtoBuf

The two main declarations in a `.proto` file are `message` and `service`. A `message` defines a data structure. Its fields can be strings, numbers, other messages, and so on. Use `repeated` for lists and `map` for mappings. A `service` defines a set of RPC methods, each of which takes one message type and returns one message type.

The number after each field is its field number, which identifies the field in the binary encoding. Do not change it once the message is in use. Field tags for numbers 1–15 take only one byte, so assign those numbers to the fields you use most often.

In proto3, a string, number, or similar field without a label cannot distinguish “not set” from “set to the default value.” Add `optional` when you need that distinction. For the full syntax, see the [proto3 language guide](https://protobuf.dev/programming-guides/proto3/). In the newer [Editions](https://protobuf.dev/editions/overview/) format, an `edition` declaration replaces `syntax = "proto2"` and `syntax = "proto3"`. The binary encoding stays the same.

The following example is adapted from the official gRPC [helloworld](https://github.com/grpc/grpc-go/tree/master/examples/helloworld) example. Create a Go module named `hello` with `go mod init hello`, then create `hello.proto` in the module’s root directory:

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

The `go_package` option sets the import path of the generated Go code.

protoc uses a `--<language>_out` flag to specify the target language and output directory. For Python, for example, use `--python_out=OUT_DIR`. The Go code generators are separate plugins that you need to install:

```sh
$ go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
$ go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

By default, the plugins are installed in `$(go env GOPATH)/bin`. That directory must be in your `PATH` for protoc to find them.

Then run the following command to generate `helloworld/hello.pb.go`:

```sh
$ protoc --go_out=. --go_opt=module=hello hello.proto
```

The `module=hello` option removes the module name from the import path, so the code goes directly into the matching directory of the current module.

*Note: `google.golang.org/protobuf` has replaced the older Go library `github.com/golang/protobuf`. Use the newer library in new projects.*

The ProtoBuf libraries provide `Marshal` and `Unmarshal` methods for serialization and deserialization. Compared with text formats such as XML, ProtoBuf’s binary encoding is typically more compact and faster to parse. The difference depends on the data structures and implementation, so benchmark your own workload.

### gRPC

A gRPC server runs on the server side, and the client uses a stub. Through the stub, the client calls methods on the server synchronously or asynchronously. The two sides communicate using the [gRPC protocol](https://github.com/grpc/grpc/blob/master/doc/PROTOCOL-HTTP2.md), which is based on HTTP/2. In addition to calls with one request and one response, gRPC supports client streaming, server streaming, and bidirectional streaming. Messages within a single call stay in order.

To install the runtime library for your language, see its quick start in the [official gRPC documentation](https://grpc.io/docs/), such as the [Go quick start](https://grpc.io/docs/languages/go/quickstart/).

For the `hello.proto` file above, enable both plugins when generating the code:

```sh
$ protoc --go_out=. --go_opt=module=hello \
    --go-grpc_out=. --go-grpc_opt=module=hello \
    hello.proto
```

The command generates `hello.pb.go` and `hello_grpc.pb.go` in the `helloworld` directory. The first contains the message types, and the second contains the interface code for the client and server.

*Note: The old `--go_out=plugins=grpc:.` form is no longer supported.*

#### Implementing the Server

The following excerpt shows the main server code in `hello_grpc.pb.go`. Do not edit the generated files by hand.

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

You need to implement the `GreeterServer` interface and embed `UnimplementedGreeterServer`, so that your code still compiles if methods are added to the service later. To start the service, listen on a port, create a gRPC server, register the service, and begin serving requests.

Save the following code as `server/main.go`:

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

// SayHello implements the method in the GreeterServer interface.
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

Download the dependencies and start the server:

```bash
$ go mod tidy
$ go run ./server
2026/12/22 10:00:00 server listening at [::]:50051
```

#### Writing the Client

The following excerpt shows the main client code in `hello_grpc.pb.go`.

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

The client creates a connection and a stub, then sends requests as if it were calling local methods. Save the following code as `client/main.go`:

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
	// This example does not use TLS. Configure transport credentials in production.
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewGreeterClient(conn)

	// An optional command-line argument specifies the name.
	name := defaultName
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	// The context sets a timeout for the call.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	log.Printf("Greeting: %s", r.GetMessage())
}
```

Run the client in another terminal to see the message returned by the server:

```bash
$ go run ./client
2026/12/22 10:00:05 Greeting: Hello world
```
