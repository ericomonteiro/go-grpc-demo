package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	pb "github.com/ericomonteiro/go-grpc-demo/proto"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type server struct {
	pb.UnimplementedCustomerServiceServer
	db *sql.DB
}

func (s *server) UpsertCustomer(ctx context.Context, req *pb.UpsertCustomerRequest) (*pb.UpsertCustomerResponse, error) {
	var customer pb.Customer
	var createdAt, updatedAt time.Time
	created := false

	if req.Id == 0 {
		query := `
			INSERT INTO customers (name, email, phone, created_at, updated_at)
			VALUES ($1, $2, $3, NOW(), NOW())
			RETURNING id, name, email, phone, created_at, updated_at
		`
		err := s.db.QueryRowContext(ctx, query, req.Name, req.Email, req.Phone).Scan(
			&customer.Id, &customer.Name, &customer.Email, &customer.Phone, &createdAt, &updatedAt,
		)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to create customer: %v", err)
		}
		created = true
	} else {
		query := `
			UPDATE customers
			SET name = $1, email = $2, phone = $3, updated_at = NOW()
			WHERE id = $4
			RETURNING id, name, email, phone, created_at, updated_at
		`
		err := s.db.QueryRowContext(ctx, query, req.Name, req.Email, req.Phone, req.Id).Scan(
			&customer.Id, &customer.Name, &customer.Email, &customer.Phone, &createdAt, &updatedAt,
		)
		if err == sql.ErrNoRows {
			query = `
				INSERT INTO customers (name, email, phone, created_at, updated_at)
				VALUES ($1, $2, $3, NOW(), NOW())
				RETURNING id, name, email, phone, created_at, updated_at
			`
			err = s.db.QueryRowContext(ctx, query, req.Name, req.Email, req.Phone).Scan(
				&customer.Id, &customer.Name, &customer.Email, &customer.Phone, &createdAt, &updatedAt,
			)
			if err != nil {
				return nil, status.Errorf(codes.Internal, "failed to create customer: %v", err)
			}
			created = true
		} else if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to update customer: %v", err)
		}
	}

	customer.CreatedAt = timestamppb.New(createdAt)
	customer.UpdatedAt = timestamppb.New(updatedAt)

	return &pb.UpsertCustomerResponse{
		Customer: &customer,
		Created:  created,
	}, nil
}

func (s *server) GetCustomer(ctx context.Context, req *pb.GetCustomerRequest) (*pb.GetCustomerResponse, error) {
	var customer pb.Customer
	var createdAt, updatedAt time.Time

	query := `
		SELECT id, name, email, phone, created_at, updated_at
		FROM customers
		WHERE id = $1
	`
	err := s.db.QueryRowContext(ctx, query, req.Id).Scan(
		&customer.Id, &customer.Name, &customer.Email, &customer.Phone, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "customer not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get customer: %v", err)
	}

	customer.CreatedAt = timestamppb.New(createdAt)
	customer.UpdatedAt = timestamppb.New(updatedAt)

	return &pb.GetCustomerResponse{
		Customer: &customer,
	}, nil
}

func (s *server) ListCustomers(ctx context.Context, req *pb.ListCustomersRequest) (*pb.ListCustomersResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	var total int32
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM customers").Scan(&total)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to count customers: %v", err)
	}

	query := `
		SELECT id, name, email, phone, created_at, updated_at
		FROM customers
		ORDER BY id
		LIMIT $1 OFFSET $2
	`
	rows, err := s.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list customers: %v", err)
	}
	defer rows.Close()

	var customers []*pb.Customer
	for rows.Next() {
		var customer pb.Customer
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&customer.Id, &customer.Name, &customer.Email, &customer.Phone, &createdAt, &updatedAt,
		)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to scan customer: %v", err)
		}

		customer.CreatedAt = timestamppb.New(createdAt)
		customer.UpdatedAt = timestamppb.New(updatedAt)
		customers = append(customers, &customer)
	}

	if err := rows.Err(); err != nil {
		return nil, status.Errorf(codes.Internal, "error iterating customers: %v", err)
	}

	return &pb.ListCustomersResponse{
		Customers: customers,
		Total:     total,
	}, nil
}

func initDB() (*sql.DB, error) {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "grpc_user")
	dbPassword := getEnv("DB_PASSWORD", "grpc_password")
	dbName := getEnv("DB_NAME", "grpc_demo")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	port := getEnv("GRPC_SERVER_PORT", "50051")
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCustomerServiceServer(grpcServer, &server{db: db})

	log.Printf("gRPC server listening on port %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
