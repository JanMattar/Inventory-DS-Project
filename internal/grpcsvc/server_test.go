package grpcsvc

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	inventoryv1 "github.com/your-team/inventory/gen/inventory/v1"
	"github.com/your-team/inventory/internal/executor"
	"github.com/your-team/inventory/internal/sm"
)

// A client that sends the Client-Id and Request-Seq of a delete again with
// an AddStock gets the delete's saved answer, which holds no product. The
// RPC must answer 400 (INVALID_ARGUMENT), not panic and crash the server.
func TestSeqReusedByAnotherKindOfWrite(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	exec := executor.New(sm.NewState())
	go exec.Run(ctx)
	s := NewWith("n1", exec)

	if _, err := s.CreateProduct(ctx, &inventoryv1.CreateProductRequest{SkuId: "apple", Name: "Apple", Stock: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateProduct(ctx, &inventoryv1.CreateProductRequest{SkuId: "pear", Name: "Pear"}); err != nil {
		t.Fatal(err)
	}
	zed := metadata.NewIncomingContext(ctx, metadata.Pairs("client-id", "zed", "request-seq", "1"))
	if _, err := s.runWrite(zed, deleteCommand([]*inventoryv1.DeleteProductsRequest{{SkuId: "pear"}})); err != nil {
		t.Fatalf("delete: %v", err)
	}

	_, err := s.AddStock(zed, &inventoryv1.AddStockRequest{SkuId: "apple", Add: 1})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("AddStock with the delete's seq: err = %v, want INVALID_ARGUMENT", err)
	}
	// The server still works, and apple was not changed.
	p, err := s.AddStock(ctx, &inventoryv1.AddStockRequest{SkuId: "apple", Add: 1})
	if err != nil || p.GetProduct().GetStock() != 4 {
		t.Fatalf("AddStock afterwards: %v %v, want stock 4", p, err)
	}
}
