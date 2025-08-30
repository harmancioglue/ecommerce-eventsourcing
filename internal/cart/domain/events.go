package domain

import "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"

// cart events
const (
	ProductAddedToCartEventType     domain.EventType = "cart.ProductAddedToCart"
	ProductRemovedFromCartEventType domain.EventType = "cart.ProductRemovedFromCart"
	CartClearedEventType            domain.EventType = "cart.CartCleared"
)

//event structs

type ProductAddedToCartEventData struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

type ProductRemovedFromCartEventData struct {
	ProductID string `json:"product_id"`
}

type CartClearedEventData struct {
	Reason string `json:"reason"`
}
