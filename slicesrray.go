package main

import "fmt"

func main() {
	fmt.Println("=== APRENDENDO ARRAYS E SLICES ===")

	// 1. ARRAY - tamanho fixo
	var livrosArray [3]string
	livrosArray[0] = "Dom Casmurro"
	livrosArray[1] = "O Cortiço"
	livrosArray[2] = "Iracema"

	fmt.Println("ARRAY (tamanho fixo):", livrosArray)
	fmt.Println("Tamanho do array:", len(livrosArray))

	// 2. SLICE - tamanho dinâmico (o que mais usamos!)
	var livrosSlice []string
	fmt.Println("Slice vazio:", livrosSlice)
	fmt.Println("Tamanho:", len(livrosSlice))

	// Adicionando elementos ao slice
	livrosSlice = append(livrosSlice, "1984")
	livrosSlice = append(livrosSlice, "Brave New World")

	fmt.Println("Slice após append:", livrosSlice)
	fmt.Println("Tamanho agora:", len(livrosSlice))
}
