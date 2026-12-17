package main

import "fmt"

func main() {
	// 1. Constant (never changes while the program runs)
	const discountRate = 0.10

	// 2. Standard 3-part "for" loop (init; condition; post)
	for orderNum := 1; orderNum <= 5; orderNum++ {
		// Short variable declaration (:=) creates a new int variable
		orderTotal := orderNum * 50000 // Rp50.000 up to Rp250.000

		// 3. Conditional branching (no parentheses needed around conditions)
		if orderTotal >= 200000 {
			// Explicit type conversion: int -> float64 so we can multiply by 0.10
			finalPrice := float64(orderTotal) * (1 - discountRate)
			fmt.Printf("Order %d: VIP Tier (10%% off -> Rp%.0f)\n", orderNum, finalPrice)

		} else if orderTotal >= 100000 {
			finalPrice := float64(orderTotal) * (1 - discountRate)
			fmt.Printf("Order %d: Regular Tier (10%% off -> Rp%.0f)\n", orderNum, finalPrice)

		} else {
			fmt.Printf("Order %d: Starter Tier (No discount -> Rp%d)\n", orderNum, orderTotal)
		}
	}
}
