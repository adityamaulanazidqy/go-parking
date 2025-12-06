package models

type Car struct {
	RegistrationNumber string
	Colour             string
	SlotNumber         int
	EntryTime          int64
}

func NewCar(registrationNumber, colour string, slotNumber int, entryTime int64) *Car {
	return &Car{
		RegistrationNumber: registrationNumber,
		Colour:             colour,
		SlotNumber:         slotNumber,
		EntryTime:          entryTime,
	}
}
