package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	pb "github.com/ericomonteiro/go-grpc-demo/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RestServer struct {
	grpcClient pb.CustomerServiceClient
	grpcConn   *grpc.ClientConn
}

type UpsertCustomerRequest struct {
	ID    int32  `json:"id,omitempty"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone,omitempty"`
}

type CustomerResponse struct {
	ID        int32  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type UpsertResponse struct {
	Customer CustomerResponse `json:"customer"`
	Created  bool             `json:"created"`
}

type ListCustomersResponse struct {
	Customers []CustomerResponse `json:"customers"`
	Total     int32              `json:"total"`
	Page      int32              `json:"page"`
	PageSize  int32              `json:"page_size"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewRestServer(grpcServerAddr string) (*RestServer, error) {
	conn, err := grpc.Dial(grpcServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
	}

	client := pb.NewCustomerServiceClient(conn)

	return &RestServer{
		grpcClient: client,
		grpcConn:   conn,
	}, nil
}

func (s *RestServer) Close() {
	if s.grpcConn != nil {
		s.grpcConn.Close()
	}
}

func (s *RestServer) UpsertCustomerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req UpsertCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Email == "" {
		s.sendError(w, "Name and email are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcReq := &pb.UpsertCustomerRequest{
		Id:    req.ID,
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
	}

	resp, err := s.grpcClient.UpsertCustomer(ctx, grpcReq)
	if err != nil {
		s.sendError(w, "Failed to upsert customer: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := UpsertResponse{
		Customer: s.convertCustomer(resp.Customer),
		Created:  resp.Created,
	}

	s.sendJSON(w, response, http.StatusOK)
}

func (s *RestServer) GetCustomerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		s.sendError(w, "ID parameter is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		s.sendError(w, "Invalid ID parameter", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcReq := &pb.GetCustomerRequest{
		Id: int32(id),
	}

	resp, err := s.grpcClient.GetCustomer(ctx, grpcReq)
	if err != nil {
		s.sendError(w, "Failed to get customer: "+err.Error(), http.StatusNotFound)
		return
	}

	response := s.convertCustomer(resp.Customer)
	s.sendJSON(w, response, http.StatusOK)
}

func (s *RestServer) ListCustomersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	page := int32(1)
	pageSize := int32(10)

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = int32(p)
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = int32(ps)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcReq := &pb.ListCustomersRequest{
		Page:     page,
		PageSize: pageSize,
	}

	resp, err := s.grpcClient.ListCustomers(ctx, grpcReq)
	if err != nil {
		s.sendError(w, "Failed to list customers: "+err.Error(), http.StatusInternalServerError)
		return
	}

	customers := make([]CustomerResponse, 0, len(resp.Customers))
	for _, customer := range resp.Customers {
		customers = append(customers, s.convertCustomer(customer))
	}

	response := ListCustomersResponse{
		Customers: customers,
		Total:     resp.Total,
		Page:      page,
		PageSize:  pageSize,
	}

	s.sendJSON(w, response, http.StatusOK)
}

func (s *RestServer) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	}

	s.sendJSON(w, response, http.StatusOK)
}

func (s *RestServer) convertCustomer(customer *pb.Customer) CustomerResponse {
	createdAt := ""
	if customer.CreatedAt != nil {
		createdAt = customer.CreatedAt.AsTime().Format(time.RFC3339)
	}

	updatedAt := ""
	if customer.UpdatedAt != nil {
		updatedAt = customer.UpdatedAt.AsTime().Format(time.RFC3339)
	}

	return CustomerResponse{
		ID:        customer.Id,
		Name:      customer.Name,
		Email:     customer.Email,
		Phone:     customer.Phone,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func (s *RestServer) sendJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (s *RestServer) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

func StartRestServer(grpcServerAddr, restPort string) error {
	server, err := NewRestServer(grpcServerAddr)
	if err != nil {
		return fmt.Errorf("failed to create REST server: %w", err)
	}
	defer server.Close()

	http.HandleFunc("/health", server.HealthCheckHandler)
	http.HandleFunc("/api/customers/upsert", server.UpsertCustomerHandler)
	http.HandleFunc("/api/customers/get", server.GetCustomerHandler)
	http.HandleFunc("/api/customers/list", server.ListCustomersHandler)

	log.Printf("REST API server listening on port %s", restPort)
	log.Printf("Connected to gRPC server at %s", grpcServerAddr)
	log.Println("Available endpoints:")
	log.Println("  GET  /health")
	log.Println("  POST /api/customers/upsert")
	log.Println("  GET  /api/customers/get?id=<id>")
	log.Println("  GET  /api/customers/list?page=<page>&page_size=<size>")

	return http.ListenAndServe(":"+restPort, nil)
}
