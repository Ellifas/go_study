package main

import "fmt"

func main() {
	var numero int
	fmt.Print("Digite um numero!")
	fmt.Scan(&numero)
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", numero, i, numero*i)
	}
	for i := 1; i <= 10; i++ {
		fmt.Printf("(%d + 1) * %d = %d\n", numero, i, (numero+1)*i)
	}
}
