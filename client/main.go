package main

import (
	"log"
	"time"

	pb "client/proto/gen"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {

	cert := "cert.pem"

	creds, err := credentials.NewClientTLSFromFile(cert, "")

	if err != nil {
		log.Fatalf("Failed to load credentials", err)
	}
	addr := "localhost:50001"

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(creds))

	if err != nil {
		log.Fatalln("Did not connect", err)
	}
	defer conn.Close()

	client := pb.NewCalculatorClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req := pb.AddRequest{
		A: 10,
		B: 20,
	}
	res, err := client.Add(ctx, &req)

	if err != nil {
		log.Fatalln("Could not add", err)
	}
	log.Println("The sum is :", res.Sum)
}
