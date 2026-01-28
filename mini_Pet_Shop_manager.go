package main

import "fmt"

//form to store pet
type Pet struct {
	Name      string
	Type      string
	Age       int
	price     []float64
	available bool
}

//function to describe pet
func describePet(p Pet) string {
	txt := fmt.Sprintf(" %s  is a %d  years old %s and cost price $ %.2f", p.Name, p.Age, p.Type, p.price[0])
	//use if state to print yes or no
	if p.available == true {
		fmt.Println("Yes")
	} else {
		fmt.Println("No")
	}

	return txt
}

//pet store form values
func main() {
	p := Pet{
		Name:      "max",
		Type:      "dog",
		Age:       3,
		price:     []float64{450.00},
		available: false,
	}

	fmt.Println(describePet(p))

}
