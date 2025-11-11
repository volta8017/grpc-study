package main

import (
	"context"
	"errors"
	pb "grpc-study/hello-server/proto"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type server struct {
	pb.UnimplementedSayHelloServer
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	// return &pb.HelloResponse{
	// 	ResponseMsg: "Hello " + req.RequestName,
	// }, nil

	//获取元数据信息
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, errors.New("无法获取元数据")
	}
	var appId string
	var appKey string
	if v, ok := md["appid"]; ok {
		appId = v[0]
	}
	if v, ok := md["appkey"]; ok {
		appKey = v[0]
	}
	if appId != "caiziman" || appKey != "123123" {
		return nil, errors.New("appid或appkey错误")
	}
	return &pb.HelloResponse{
		ResponseMsg: "Hello " + req.RequestName,
	}, nil
}

func main() {

	// creds, err := credentials.NewServerTLSFromFile("E:\\gofile\\grpc-study\\key\\test.pem",
	// 	"E:\\gofile\\grpc-study\\key\\test.key")

	// if err != nil {
	// 	panic(err)
	// }

	//开启端口
	listen, err := net.Listen("tcp", ":8080")
	//创建grpc服务器
	s := grpc.NewServer()
	// s := grpc.NewServer(grpc.Creds(creds))
	//注册服务
	pb.RegisterSayHelloServer(s, &server{})
	//启动服务器

	err = s.Serve(listen)
	if err != nil {
		panic(err)
	}
}
