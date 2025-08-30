package query

import (
	"harmancioglue/ecommerce-eventsourcing/internal/cart/domain"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	"time"
)

type CartQueryHandler struct {
	cartReadModel *readmodel.CartReadModel
}

func NewCartQueryHandler(cartReadModel *readmodel.CartReadModel) *CartQueryHandler {
	return &CartQueryHandler{
		cartReadModel: cartReadModel,
	}
}

type ActiveCartsCountResponse struct {
	Count int `json:"count"`
}

// Query DTOs
type GetCartQuery struct {
	CustomerID string `json:"customer_id"`
}

type CartResponse struct {
	CustomerID string             `json:"customer_id"`
	Items      []*domain.CartItem `json:"items"`
	Total      float64            `json:"total"`
	ItemCount  int                `json:"item_count"`
	UpdatedAt  time.Time          `json:"updated_at"`
	IsEmpty    bool               `json:"is_empty"`
}

// Query Handlers
func (h *CartQueryHandler) GetCart(query GetCartQuery) *CartResponse {
	cart := h.cartReadModel.GetCart(query.CustomerID)

	return &CartResponse{
		CustomerID: string(cart.CustomerID),
		Items:      cart.Items,
		Total:      cart.Total,
		ItemCount:  cart.GetItemCount(),
		UpdatedAt:  cart.UpdatedAt,
		IsEmpty:    cart.IsEmpty(),
	}
}

func (h *CartQueryHandler) GetActiveCartsCount() *ActiveCartsCountResponse {
	count := h.cartReadModel.GetActiveCartsCount()

	return &ActiveCartsCountResponse{
		Count: count,
	}
}
