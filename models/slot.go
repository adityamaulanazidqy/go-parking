package models

type Slot struct {
	SlotNumber         int
	IsAvailable        bool
	RegistrationNumber string
	EntryTime          int64
}

func NewSlot(slotNumber int) *Slot {
	return &Slot{
		SlotNumber:         slotNumber,
		IsAvailable:        true,
		RegistrationNumber: "",
		EntryTime:          0,
	}
}
