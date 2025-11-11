package main

import (
	"context"
	pb "grpc-study/hello-server/proto"

	"google.golang.org/grpc"
)

type PerRPCCredentials interface {
	// GetRequestMetadata gets the current request metadata, refreshing
	// tokens if required. This should be called by the transport layer on
	// each request, and the data should be populated in headers or other
	// context.

	GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error)
	RequireTransportSecurity() bool
}
type ClietTokenAuth struct {
}

// 自定义token
func (c *ClietTokenAuth) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	return map[string]string{
		"appId":  "caiziman",
		"appKey": "123123",
	}, nil
}

func (c *ClietTokenAuth) RequireTransportSecurity() bool {
	return false
}

// type GetPerRPCCredentials struct {
// 	creds credentials.TransportCredentials
// }

func main() {
	//加密传输
	// creds, err := credentials.NewClientTLSFromFile("E:\\gofile\\grpc-study\\key\\test.pem", "*.example.com")
	// if err != nil {
	// 	panic("无法加载证书: " + err.Error())
	// }
	//连接到server端，此处禁用安全传输，没有加密和验证
	var opts []grpc.DialOption

	opts = append(opts, grpc.WithInsecure())

	opts = append(opts, grpc.WithPerRPCCredentials(&ClietTokenAuth{}))

	// conn, err := grpc.Dial("127.0.0.1:8080", grpc.WithTransportCredentials(creds))

	conn, err := grpc.Dial("127.0.0.1:8080", opts...)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	//建立连接
	client := pb.NewSayHelloClient(conn)
	resp, err := client.SayHello(context.Background(), &pb.HelloRequest{
		RequestName: "张三",
	})
	if err != nil {
		panic("调用服务失败: " + err.Error())
	}
	println(resp.GetResponseMsg())

}
