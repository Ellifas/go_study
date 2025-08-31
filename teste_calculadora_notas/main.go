package main

import (
	"fmt"
)

func calcularMedia(notas []float64) float64 {
	soma := 0.0
	for _, nota := range notas {
		soma += nota
	}
	return soma / float64(len(notas))
}

func verificarSituacao(media float64) string {
	if media >= 7 {
		return "aproved"
	} else {
		return "reproved"
	}
}

func main() {
	var nome string
	var notas []float64
	fmt.Print("Digite o seu nome aqui")
	fmt.Scan(&nome)

	for i := 1; i <= 3; i++ {
		var nota float64
		fmt.Printf("Digite a nota %d: ", i)
		fmt.Scan(&nota)
		notas = append(notas, nota)
	}
	media := calcularMedia(notas)
	situacao := verificarSituacao(media)

	fmt.Printf("\nAluno: %s\n", nome)
	fmt.Printf("Média: %.2f\n", media)
	fmt.Printf("Situação: %s\n", situacao)
}
