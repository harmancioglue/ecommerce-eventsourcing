package domain

import (
	"errors"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"time"
)

type CartItem struct {
	ProductID   string    `json:"product_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	Price       float64   `json:"price"`
	AddedAt     time.Time `json:"added_at"`
}

type Cart struct {
	CustomerID domain.AggregateID `json:"customer_id"`
	Items      []*CartItem        `json:"items"`
	Total      float64            `json:"total"`
	UpdatedAt  time.Time          `json:"updated_at"`
	Version    int                `json:"version"`
}

func (c *Cart) AddProduct(productID, productName string, quantity int, price float64) error {
	if quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	if price <= 0 {
		return errors.New("price must be greater than zero")
	}

	for _, item := range c.Items {
		if item.ProductID == productID {
			item.Quantity += quantity
			c.UpdatedAt = time.Now().UTC()
			c.CalculateTotal()
			return nil
		}
	}

	c.Items = append(c.Items, &CartItem{
		ProductID:   productID,
		ProductName: productName,
		Quantity:    quantity,
		Price:       price,
		AddedAt:     time.Now().UTC(),
	})

	c.UpdatedAt = time.Now().UTC()
	c.CalculateTotal()

	return nil
}

func (c *Cart) Clear() {
	c.Items = make([]*CartItem, 0)
	c.UpdatedAt = time.Now().UTC()
	c.Total = 0
}

func (c *Cart) RemoveProduct(productID string) error {
	for i, item := range c.Items {
		if item.ProductID == productID {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			c.UpdatedAt = time.Now().UTC()
			c.CalculateTotal()
			return nil
		}
	}

	return errors.New("product not found")
}

func (c *Cart) CalculateTotal() {
	c.Total = 0
	for _, item := range c.Items {
		c.Total += item.Price * float64(item.Quantity)
	}
}

func (c *Cart) IsEmpty() bool {
	return len(c.Items) == 0
}

func (c *Cart) GetItemCount() int {
	count := 0
	for _, item := range c.Items {
		count += item.Quantity
	}
	return count
}

func NewCart(customerID domain.AggregateID) *Cart {
	return &Cart{
		Items:      make([]*CartItem, 0),
		UpdatedAt:  time.Now().UTC(),
		Total:      0,
		Version:    0,
		CustomerID: customerID,
	}
}
