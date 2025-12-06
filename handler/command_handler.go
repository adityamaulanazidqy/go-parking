package handlers

import (
	"fmt"
	"go-parking/services"

	"strconv"
	"strings"
)

type CommandHandler struct {
	parkingService *services.ParkingService
}

func NewCommandHandler(parkingService *services.ParkingService) *CommandHandler {
	return &CommandHandler{
		parkingService: parkingService,
	}
}

func (ch *CommandHandler) Handle(command string) string {
	parts := strings.Fields(command)

	if len(parts) == 0 {
		return ""
	}

	action := parts[0]

	switch action {
	case "park":
		if len(parts) < 2 {
			return "Error: park memerlukan nomor plat"
		}
		registrationNumber := parts[1]
		return ch.parkingService.Park(registrationNumber)

	case "leave":
		if len(parts) < 3 {
			return "Error: leave memerlukan nomor plat dan jam"
		}
		registrationNumber := parts[1]
		hours, err := strconv.Atoi(parts[2])
		if err != nil {
			return "Error: jam harus berupa angka"
		}
		return ch.parkingService.Leave(registrationNumber, hours)

	case "status":
		return ch.parkingService.GetStatus()

	default:
		return fmt.Sprintf("Error: perintah '%s' tidak dikenali", action)
	}
}
