package main 

import "fmt"

func main() {
	//1.Define a constant for the tax rate
	const taxRate = 0.05

	//2 use loop to make 5 employee salaries
	for employees := 1; employees <= 5; employees++ {
		//give each employees base salary of i * 3000000
		baseSalary := employees * 30

		//looping for each employee to calculate their final salary after tax
	if baseSalary >= 60 {
		finalSalary := float64(baseSalary) * (1 - taxRate)
		fmt.Printf("Employee %d: High Salary (5%% tax -> Rp%.0f)\n", employees, finalSalary)
	} else if baseSalary >= 40 {
		finalSalary := float64(baseSalary) * (1 - taxRate)
		fmt.Printf("Employee %d: Medium Salary (5%% tax -> Rp%.0f)\n", employees, finalSalary)
	}else {
		fmt.Printf("Employee %d: Low Salary (No tax -> Rp%d)\n", employees, baseSalary)
	}
  }
}

