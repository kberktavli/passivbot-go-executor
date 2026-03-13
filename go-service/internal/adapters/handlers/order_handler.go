package handlers

import (
	"fmt"
	"go-service/internal/core/domain"
	"go-service/internal/core/ports"

	"github.com/gofiber/fiber/v3"
)

type SignalHandler struct {
	service ports.OrderService
}

func NewSignalHandler(service ports.OrderService) *SignalHandler {
	return &SignalHandler{
		service: service,
	}
}

func (h *SignalHandler) HandleSignal(c fiber.Ctx) error {
	var incomingSignal domain.Signal

	if err := c.Bind().JSON(&incomingSignal); err != nil {
		fmt.Println("[-] JSON Parse hatası", err)
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Geçersiz veri formatı"})
	}
	fmt.Printf("\n[🌐 SIGNAL HANDLER] Web'den yeni bir SİNYAL yakalandı! Servise iletiliyor...\n")

	err := h.service.ProcessSignal(&incomingSignal)
	if err != nil {
		fmt.Println("[-] Servis işlem hatası", err)
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": err.Error()})
	}
	return c.Status(200).JSON(fiber.Map{
		"status":  "success",
		"message": "Sinyal başarıyla işlendi ve borsaya iletildi!",
	})
}
