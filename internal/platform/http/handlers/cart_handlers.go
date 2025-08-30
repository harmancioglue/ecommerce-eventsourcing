package handlers

import (
	"github.com/gofiber/fiber/v2"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query"
)

type CartHandlers struct {
	commandHandler *command.CartCommandHandler
	queryHandler   *query.CartQueryHandler
}

func NewCartHandlers(commandHandler *command.CartCommandHandler, queryHandler *query.CartQueryHandler) *CartHandlers {
	return &CartHandlers{
		commandHandler: commandHandler,
		queryHandler:   queryHandler,
	}
}

func (h *CartHandlers) AddProduct(c *fiber.Ctx) error {
	var req command.AddProductToCartCommand
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	err := h.commandHandler.AddProductToCart(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{"message": "Product added to cart successfully"})
}

func (h *CartHandlers) RemoveProduct(c *fiber.Ctx) error {
	var req command.RemoveProductFromCartCommand
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	err := h.commandHandler.RemoveProductFromCart(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(200).JSON(fiber.Map{"message": "Product removed from cart successfully"})
}

func (h *CartHandlers) Clear(c *fiber.Ctx) error {
	var req command.ClearCartCommand
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	err := h.commandHandler.ClearCart(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(200).JSON(fiber.Map{"message": "Cart cleared successfully"})
}

func (h *CartHandlers) GetCart(c *fiber.Ctx) error {
	customerID := c.Params("customerID")
	if customerID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Customer ID is required"})
	}

	query := query.GetCartQuery{CustomerID: customerID}
	response := h.queryHandler.GetCart(query)

	return c.JSON(response)
}

func (h *CartHandlers) GetActiveCartsCount(c *fiber.Ctx) error {
	response := h.queryHandler.GetActiveCartsCount()
	return c.JSON(response)
}
