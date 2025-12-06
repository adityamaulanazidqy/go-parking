package main

import (
	"fmt"
	handlers "go-parking/handler"
	"go-parking/models"
	"go-parking/services"
	"go-parking/utils"
	"os"

	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <filename>")
		os.Exit(1)
	}

	filename := os.Args[1]

	commands, err := utils.ReadCommandsFromFile(filename)
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}

	var parkingService *services.ParkingService
	commandHandler := &handlers.CommandHandler{}

	for _, command := range commands {
		command = strings.TrimSpace(command)
		if command == "" {
			continue
		}

		if strings.HasPrefix(command, "create_parking_lot") {
			parts := strings.Fields(command)

			if len(parts) < 2 {
				fmt.Println("Error: create_parking_lot memerlukan kapasitas")
				continue
			}

			capacity, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Error: kapasitas harus berupa angka")
				continue
			}

			parkingLot := models.NewParkingLot(capacity)
			parkingService = services.NewParkingService(parkingLot)
			commandHandler = handlers.NewCommandHandler(parkingService)
			continue
		}

		if parkingService == nil {
			fmt.Println("Error: create_parking_lot harus dijalankan terlebih dahulu")
			continue
		}

		output := commandHandler.Handle(command)
		if output != "" {
			fmt.Println(output)
		}
	}
}
