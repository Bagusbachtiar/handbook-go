package tax

// CalculateNetSalary deducts 5% tax if salary >= 60, otherwise returns full salary.
func CalculateNetSalary(base int) int {
	if base >= 60 {
		return int(float64(base) * 0.95)
	}
	return base
}
