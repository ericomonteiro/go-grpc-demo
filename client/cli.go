package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	pb "github.com/ericomonteiro/go-grpc-demo/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func RunCLI(serverAddr string, args []string) error {
	if len(args) < 1 {
		printUsage()
		os.Exit(1)
	}

	conn, err := grpc.Dial(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	client := pb.NewCustomerServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	command := args[0]

	switch command {
	case "upsert":
		return handleUpsert(ctx, client, args[1:])
	case "get":
		return handleGet(ctx, client, args[1:])
	case "list":
		return handleList(ctx, client, args[1:])
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}

	return nil
}

func handleUpsert(ctx context.Context, client pb.CustomerServiceClient, args []string) error {
	if len(args) < 2 {
		fmt.Println("Usage: client upsert <name> <email> [phone] [id]")
		os.Exit(1)
	}

	name := args[0]
	email := args[1]
	phone := ""
	var id int32 = 0

	if len(args) > 2 {
		phone = args[2]
	}
	if len(args) > 3 {
		idVal, err := strconv.Atoi(args[3])
		if err != nil {
			return fmt.Errorf("invalid ID: %w", err)
		}
		id = int32(idVal)
	}

	req := &pb.UpsertCustomerRequest{
		Id:    id,
		Name:  name,
		Email: email,
		Phone: phone,
	}

	resp, err := client.UpsertCustomer(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to upsert customer: %w", err)
	}

	action := "updated"
	if resp.Created {
		action = "created"
	}

	fmt.Printf("Customer %s successfully:\n", action)
	printCustomer(resp.Customer)

	return nil
}

func handleGet(ctx context.Context, client pb.CustomerServiceClient, args []string) error {
	if len(args) < 1 {
		fmt.Println("Usage: client get <id>")
		os.Exit(1)
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid ID: %w", err)
	}

	req := &pb.GetCustomerRequest{
		Id: int32(id),
	}

	resp, err := client.GetCustomer(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to get customer: %w", err)
	}

	fmt.Println("Customer found:")
	printCustomer(resp.Customer)

	return nil
}

func handleList(ctx context.Context, client pb.CustomerServiceClient, args []string) error {
	page := int32(1)
	pageSize := int32(10)

	if len(args) > 0 {
		p, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid page: %w", err)
		}
		page = int32(p)
	}

	if len(args) > 1 {
		ps, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid page size: %w", err)
		}
		pageSize = int32(ps)
	}

	req := &pb.ListCustomersRequest{
		Page:     page,
		PageSize: pageSize,
	}

	resp, err := client.ListCustomers(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to list customers: %w", err)
	}

	fmt.Printf("Total customers: %d\n", resp.Total)
	fmt.Printf("Showing page %d (page size: %d)\n\n", page, pageSize)

	if len(resp.Customers) == 0 {
		fmt.Println("No customers found.")
		return nil
	}

	for _, customer := range resp.Customers {
		printCustomer(customer)
		fmt.Println("---")
	}

	return nil
}

func printCustomer(customer *pb.Customer) {
	fmt.Printf("ID: %d\n", customer.Id)
	fmt.Printf("Name: %s\n", customer.Name)
	fmt.Printf("Email: %s\n", customer.Email)
	fmt.Printf("Phone: %s\n", customer.Phone)
	if customer.CreatedAt != nil {
		fmt.Printf("Created At: %s\n", customer.CreatedAt.AsTime().Format(time.RFC3339))
	}
	if customer.UpdatedAt != nil {
		fmt.Printf("Updated At: %s\n", customer.UpdatedAt.AsTime().Format(time.RFC3339))
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  client upsert <name> <email> [phone] [id]  - Create or update a customer")
	fmt.Println("  client get <id>                             - Get a customer by ID")
	fmt.Println("  client list [page] [page_size]              - List customers (default: page=1, page_size=10)")
	fmt.Println("\nEnvironment variables:")
	fmt.Println("  GRPC_SERVER_ADDR - gRPC server address (default: localhost:50051)")
}
