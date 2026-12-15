package main

import "fmt"

func main() {
	var name string
	fmt.Printf("Введите ваше имя:")
	fmt.Scanln(&name)
	fmt.Printf("Привет, %s!\n", name)
}
