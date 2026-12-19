package main

import "fmt"

// 1. Struct: groups related fields into a custom type (replaces PHP classes)
type Product struct {
	Name   string
	Stock int
}

// 2. Value Receiver 
func (p Product) CheckStock() {
	fmt.Printf("Product: %s, Stock: %d\n", p.Name, p.Stock)
}

// 3. Pointer Receiver 
func (p *Product) Sell(qty int) {
	p.Stock -= qty
}

func main() {
	myProduct := Product{Name: "Laptop", Stock: 50}

	myProduct.CheckStock() // Output: Product: Laptop, Stock: 50

	myProduct.Sell(12)
	myProduct.CheckStock() // Output: Product: Laptop, Stock: 38

}
