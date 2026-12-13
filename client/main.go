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

	addClient := pb.NewCalculatorClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	addReq := &pb.AddRequest{
		A: 10,
		B: 20,
	}
	addRes, err := addClient.Add(ctx, addReq)

	if err != nil {
		log.Fatalln("Could not add", err)
	}
	log.Println("The sum is :", addRes.Sum)

	//-----------------------------------------------------------

	greeterClient := pb.NewGreeterClient(conn)

	greeterReq := &pb.HelloRequest{
		Name: "Agam",
	}

	greeterRes, err := greeterClient.Greet(ctx, greeterReq)

	if err != nil {
		log.Fatalln("Could not greet", err)
	}

	log.Println("Hello", greeterRes.Message)

}
