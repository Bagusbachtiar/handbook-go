MAIN.GO 
//1.Define a constant for the tax rate
	const taxRate = 0.05 

//START Looping to calculate final salary for 5 employees and then return it

//if salary employee is greater than or equal to 60 do this loop. 
if baseSalary >= 60 

--finalSalary := float64(baseSalary) * (1 - taxRate)--
//float64(baseSalary) converts baseSalary from a whole number (int, like 60) into a decimal number (float64, like 60.0)
//* (1 - taxRate): Since taxRate is 0.05 (5%), 1 - 0.05 equals 0.95 (95%)—multiplying 60.0 * 0.95 calculates the remaining take-home pay (57.0) after deducting the 5% tax.




Golden Rules if/elseif Ranges 
• Going downward (>=): Always put the largest number at the top (>= 60, then >= 40, then else).
• Going upward (<): Always put the smallest number at the top (< 40, then < 60, then else).

tryout 2
package main

// import 
// "fmt"

// func main() { 
// 	for shelf := 1; shelf <= 5; shelf++ {
// 		stockShelf := shelf * 15 // Example stock calculation

// 	if stockShelf >= 60 {
// 		fmt.Printf("Shelf %d: Overstocked (%d items)\n", shelf, stockShelf)
// 	} else if stockShelf >= 30 {
// 		fmt.Printf("Shelf %d: Optimal-stock (%d items)\n", shelf, stockShelf)
// 	} else {
// 		fmt.Printf("Shelf %d: Low Stock (%d items)\n", shelf, stockShelf)
// 	}
// 	}
// }