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
		return "Aprovado"
	}
	return "Reprovado"
}

func main() {
	alunos := make(map[string][]float64)

	for {
		fmt.Println("\n--- MENU ---")
		fmt.Println("1. Cadastrar aluno")
		fmt.Println("2. Listar alunos e médias")
		fmt.Println("3. Sair")
		fmt.Print("Escolha uma opção: ")

		var opcao int
		fmt.Scanln(&opcao)

		switch opcao {
		case 1:
			var nome string
			var notas []float64

			fmt.Print("Digite o nome do aluno: ")
			fmt.Scanln(&nome)

			for i := 1; i <= 3; i++ {
				var nota float64
				fmt.Printf("Digite a nota %d: ", i)
				fmt.Scan(&nota)
				notas = append(notas, nota)
			}

			alunos[nome] = notas
			fmt.Println("Aluno cadastrado com sucesso!")

		case 2:
			if len(alunos) == 0 {
				fmt.Println("Nenhum aluno cadastrado ainda.")
			} else {
				fmt.Println("\n--- Lista de Alunos ---")
				for nome, notas := range alunos {
					media := calcularMedia(notas)
					situacao := verificarSituacao(media)
					fmt.Printf("Aluno: %s | Média: %.2f | Situação: %s\n", nome, media, situacao)
				}
			}

		case 3:
			fmt.Println("Saindo... Até logo!")
			return

		default:
			fmt.Println("Opção inválida. Tente novamente.")
		}
	}
}
