package services

func CalculateCharge(hours int) int {
	if hours <= 2 {
		return 10
	}
	additionalHours := hours - 2
	return 10 + (additionalHours * 10)
}
