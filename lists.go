package main

import "fmt"

type Product struct {
	title string
	id    string
	price float64
}

func main() {
	prices := [4]int{1, 2, 3, 4}
	fmt.Println(prices[1])
}