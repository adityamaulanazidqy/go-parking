package services

import (
	"fmt"
	"go-parking/models"
	"time"
)

type ParkingService struct {
	parkingLot *models.ParkingLot
}

func NewParkingService(parkingLot *models.ParkingLot) *ParkingService {
	return &ParkingService{
		parkingLot: parkingLot,
	}
}

func (ps *ParkingService) Park(registrationNumber string) string {
	if _, exists := ps.parkingLot.Cars[registrationNumber]; exists {
		return fmt.Sprintf("Error: Mobil %s sudah parkir", registrationNumber)
	}

	slotNumber := ps.parkingLot.GetNearestAvailableSlot()
	if slotNumber == -1 {
		return "Sorry, parking lot is full"
	}

	currentTime := time.Now().Unix()
	car := models.NewCar(registrationNumber, "", slotNumber, currentTime)
	ps.parkingLot.Cars[registrationNumber] = car
	ps.parkingLot.Slots[slotNumber].IsAvailable = false
	ps.parkingLot.Slots[slotNumber].RegistrationNumber = registrationNumber
	ps.parkingLot.Slots[slotNumber].EntryTime = currentTime

	return fmt.Sprintf("Allocated slot number: %d", slotNumber)
}

func (ps *ParkingService) Leave(registrationNumber string, hours int) string {
	car, exists := ps.parkingLot.Cars[registrationNumber]
	if !exists {
		return fmt.Sprintf("Registration number %s not found", registrationNumber)
	}

	charge := CalculateCharge(hours)

	slotNumber := car.SlotNumber
	slot := ps.parkingLot.Slots[slotNumber]
	slot.IsAvailable = true
	slot.RegistrationNumber = ""

	delete(ps.parkingLot.Cars, registrationNumber)

	ps.parkingLot.FreeSlot(slotNumber)

	return fmt.Sprintf(
		"Registration number %s with Slot Number %d is free with Charge $%d",
		registrationNumber, slotNumber, charge,
	)
}

func (ps *ParkingService) GetStatus() string {
	if len(ps.parkingLot.Cars) == 0 {
		return "Parking lot is empty"
	}

	result := "Slot No. Registration No.\n"
	for i := 1; i <= ps.parkingLot.Capacity; i++ {
		slot := ps.parkingLot.Slots[i]
		if !slot.IsAvailable {
			result += fmt.Sprintf("%d %s\n", slot.SlotNumber, slot.RegistrationNumber)
		}
	}

	return result
}
