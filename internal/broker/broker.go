package broker

import (
	"context"

	"github.com/shopspring/decimal"
)

type SideType string

const (
	BuySide  SideType = "buy"
	SellSide SideType = "sell"
)

type OrderRequest struct {
	Symbol    string
	Quantity  int
	Price     decimal.Decimal
	OrderType string
	Side      SideType
}

type OrderResponse struct {
	OrderID string
	Status  string
}

type Broker interface {
	PlaceOrder(ctx context.Context, req OrderRequest) (OrderResponse, error)
	GetPositions(ctx context.Context) ([]Position, error)
}

type Position struct {
	Symbol      string
	NetQuantity int
	AvgPrice    decimal.Decimal
}
