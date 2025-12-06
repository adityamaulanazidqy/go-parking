package models

import (
	"container/heap"
)

type ParkingLot struct {
	Capacity       int
	Slots          map[int]*Slot
	Cars           map[string]*Car
	AvailableSlots *MinHeap
}

func NewParkingLot(capacity int) *ParkingLot {
	pl := &ParkingLot{
		Capacity:       capacity,
		Slots:          make(map[int]*Slot),
		Cars:           make(map[string]*Car),
		AvailableSlots: &MinHeap{},
	}

	for i := 1; i <= capacity; i++ {
		slot := NewSlot(i)
		pl.Slots[i] = slot
		heap.Push(pl.AvailableSlots, i)
	}

	return pl
}

func (pl *ParkingLot) GetNearestAvailableSlot() int {
	if pl.AvailableSlots.Len() == 0 {
		return -1
	}
	return heap.Pop(pl.AvailableSlots).(int)
}

func (pl *ParkingLot) FreeSlot(slotNumber int) {
	heap.Push(pl.AvailableSlots, slotNumber)
}

func (pl *ParkingLot) IsFullCapacity() bool {
	return pl.AvailableSlots.Len() == 0
}

type MinHeap []int

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}
