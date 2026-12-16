package main

import "fmt"

func main() {
	var name string
	n, err := fmt.Scan(&name)
	if err != nil {
		fmt.Println("Failed to read input: ", err)
		return
	}
	fmt.Println("Read", n, "item(s):", name)
}
