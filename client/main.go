package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	restMode := flag.Bool("rest", false, "Run in REST API mode")
	restPort := flag.String("rest-port", "8080", "REST API server port")
	grpcAddr := flag.String("grpc-addr", "", "gRPC server address")
	flag.Parse()

	grpcServerAddr := *grpcAddr
	if grpcServerAddr == "" {
		grpcServerAddr = getEnv("GRPC_SERVER_ADDR", "localhost:50051")
	}

	if *restMode {
		fmt.Println("Starting client in REST API mode...")
		if err := StartRestServer(grpcServerAddr, *restPort); err != nil {
			log.Fatalf("Failed to start REST server: %v", err)
		}
	} else {
		args := flag.Args()
		if err := RunCLI(grpcServerAddr, args); err != nil {
			log.Fatalf("CLI error: %v", err)
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
