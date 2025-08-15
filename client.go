package main

import (
	"context"
	"fmt"
	"log"
	mainapipb "simpleGRPCClient/proto/gen"
	farewellpb "simpleGRPCClient/proto/gen/farewell"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	cert := "cert.pem"

	creds, err := credentials.NewClientTLSFromFile(cert, "")
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(creds))
	if err != nil {
		log.Fatal("Failed to load certiicates", err)
	}

	if err != nil {
		log.Fatal("Failed to create the client", err)
	}
	client := mainapipb.NewCacluateClient(conn)
	client_2 := mainapipb.NewGreeterClient(conn)
	client_3 := mainapipb.NewBidFarewellClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)

	defer cancel()

	req := &mainapipb.AddRequest{
		A: 10,
		B: 30,
	}

	greetReq := &mainapipb.HelloRequest{
		Name: "John",
	}

	goodByReq := &farewellpb.GoodByeRequest{
		Name: "Estifanos",
	}

	res, err := client.Add(ctx, req)
	if err != nil {
		log.Fatal("Failed to add value", err)
	}

	res2, err := client_2.Greet(ctx, greetReq)
	if err != nil {
		log.Fatal("Failed to greet value", err)
	}

	resAddFromGreeter, err := client_2.Add(ctx, greetReq)
	if err != nil {
		log.Fatal("Failed to Add from greet", err)
	}
	res3, err := client_3.BidGoodBye(ctx, goodByReq)
	if err != nil {
		log.Fatal("Failed to get goodbye value", err)
	}

	fmt.Println("Sum:", res.Sum)
	fmt.Println("Greet: ", res2.Message)
	fmt.Println("Goodbye: ", res3.Message)
	fmt.Println("Add From Greet: ", resAddFromGreeter.Message)
}
