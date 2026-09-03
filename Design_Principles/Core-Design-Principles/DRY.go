package main

// import "fmt"

// // Before (violates DRY):
// type Order struct {
// 	Item []float64
// }

// func (o Order) TotalWithTax() float64 {
// 	subtotal := 0.0
// 	for _, price := range o.Item {
// 		subtotal += price
// 	}
// 	tax := subtotal * 0.18
// 	return subtotal + tax
// }

// func (o Order) TotalWithDiscount() float64 {
// 	subtotal := 0.0
// 	for _, price := range o.Item {
// 		subtotal += price
// 	}
// 	discount := subtotal * 0.10
// 	return subtotal - discount
// }

// func main() {
// 	order := Order{Item: []float64{100, 200, 300}}
// 	fmt.Println("With tax: ", order.TotalWithTax())
// 	fmt.Println("With discount: ", order.TotalWithDiscount())
// }

// // After (follows DRY)

// type Order struct {
// 	Items []float64
// }

// // single source of truth for computing subtotal
// func (o Order) Subtotal() float64 {
// 	subtotal := 0.0
// 	for _, price := range o.Items {
// 		subtotal += price
// 	}
// 	return subtotal
// }

// func (o Order) TotalWithTax() float64 {
// 	return o.Subtotal() * 1.18
// }

// func (o Order) TotalWithDiscount() float64 {
// 	return o.Subtotal() * 0.90
// }

// func main() {
// 	order := Order{Items: []float64{100, 200, 300}}
// 	fmt.Println("With tax:", order.TotalWithTax())
// 	fmt.Println("With discount:", order.TotalWithDiscount())
// }
