package main

import "fmt"

func main() {
	var name string
	n, err := fmt.Scan(&name)
	if err != nil {
		fmt.Println("读取输入失败：", err)
		return
	}
	fmt.Println("读取了", n, "项：", name)
}
