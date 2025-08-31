package main

import (
	"estudos_go/util"
	"fmt"
)

func main() {
	numeros := []int{}
	for i := 0; i < 5; i++ {
		var numero int
		fmt.Printf("Digite o %dº número: ", i+1)
		fmt.Scan(&numero)
		numeros = append(numeros, numero)
	}

	fmt.Println("Maior número:", util.MaiorNumero(numeros))
	fmt.Println("Menor número:", util.MenorNumero(numeros))
	fmt.Println("Soma dos números:", util.SomaNumeros(numeros))
}
