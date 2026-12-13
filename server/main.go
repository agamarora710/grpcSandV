package main

import (
	"fmt"
	"log"
	"net"

	pb "server/proto/gen"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type server struct {
	pb.UnimplementedCalculatorServer
	pb.UnimplementedGreeterServer
}

func (s *server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	sum := req.A + req.B

	log.Println("Sum :", sum)
	return &pb.AddResponse{
		Sum: sum,
	}, nil
}
func (s *server) Greet(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	n := req.Name
	return &pb.HelloResponse{
		Message: fmt.Sprintf("Hello %s", n),
	}, nil
}
func main() {

	cert := "cert.pem"
	key := "key.pem"
	port := ":50001"
	lis, err := net.Listen("tcp", port)

	if err != nil {
		log.Fatal("Failed to connect", err)
	}

	creds, err := credentials.NewServerTLSFromFile(cert, key)

	if err != nil {
		log.Fatalln("Failed to laod credentials:", err)
	}

	grpcServer := grpc.NewServer(grpc.Creds(creds))

	pb.RegisterCalculatorServer(grpcServer, &server{})
	pb.RegisterGreeterServer(grpcServer, &server{})

	log.Println("Server is running on port :", port)

	err = grpcServer.Serve(lis) // grpcserver is serving on the listener of the port we created above

	if err != nil {
		log.Fatal("Failed to serve:", err)

	}

}
