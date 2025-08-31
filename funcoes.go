package main

import "fmt"

func somar(a int, b int, c int) int {
	return a*b - c
}
func verificarParouImpar(numero int) string {
	if numero%2 == 0 {
		return "É par"
	} else {
		return "É impar"
	}
}

func main() {
	var a, b, c int
	fmt.Print("digiite o número")
	fmt.Scan(&a)
	fmt.Print("digite outro valor")
	fmt.Scan(&b)
	fmt.Print("Digite o ultimo valor")
	fmt.Scan(&c)

	resultado := somar(a, b, c)
	parOuImpar := verificarParouImpar(resultado)

	fmt.Println("Resultado da conta é:", resultado)
	fmt.Println("Esse número é:", parOuImpar)
}
