package main

import (
	"log"
	"net"

	pb "server/proto/gen"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCalculatorServer
}

func (s *server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	sum := req.A + req.B

	log.Println("Sum :", sum)
	return &pb.AddResponse{
		Sum: sum,
	}, nil
}
func main() {
	port := ":50001"
	lis, err := net.Listen("tcp", port)

	if err != nil {
		log.Fatal("Failed to connect", err)
	}
	grpcServer := grpc.NewServer()

	pb.RegisterCalculatorServer(grpcServer, &server{})

	log.Println("Server is running on port :", port)

	err = grpcServer.Serve(lis) // grpcserver is serving on the listener of the port we created above

	if err != nil {
		log.Fatal("Failed to serve:", err)

	}

}
