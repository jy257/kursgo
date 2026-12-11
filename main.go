package main

import "fmt"

func main() {
	var discount int
	price := 1_250
	const quantity = 3
	total := price*quantity - discount
	fmt.Printf("Итого: %d коп.\n", total)
}
