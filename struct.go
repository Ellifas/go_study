package main

import "fmt"

// STRUCT = uma "caixinha" que guarda várias informações juntas
// Pense como se fosse uma ficha de um livro:
type Livro struct {
	Titulo string
	Autor  string
	Ano    int
}

func main() {
	fmt.Println("=== APRENDENDO STRUCTS ===")

	// Criando um livro (uma variável do tipo Livro)
	var livro1 Livro
	livro1.Titulo = "Dom Casmurro"
	livro1.Autor = "Machado de Assis"
	livro1.Ano = 1899

	fmt.Println("Livro 1:", livro1)
	fmt.Println("Só o título:", livro1.Titulo)

	// Forma mais direta de criar:
	livro2 := Livro{
		Titulo: "O Cortiço",
		Autor:  "Aluísio Azevedo",
		Ano:    1890,
	}
	livro3 := Livro{
		Titulo: "Harry Potter",
		Autor:  "JK Rowling",
		Ano:    1997,
	}

	fmt.Println("Livro 2:", livro2)

	fmt.Println("\n=== AGORA VAMOS JUNTAR: SLICE DE STRUCTS! ===")

	// Um slice que vai guardar vários livros!
	var biblioteca []Livro

	// Adicionando livros na biblioteca
	biblioteca = append(biblioteca, livro1)
	biblioteca = append(biblioteca, livro2)
	biblioteca = append(biblioteca, livro3)
	biblioteca = append(biblioteca, Livro{"1984", "George Orwell", 1949})

	fmt.Printf("Temos %d livros na biblioteca:\n", len(biblioteca))

	// Mostrando todos os livros
	for i, livro := range biblioteca {
		fmt.Printf("%d. %s - %s (%d)\n",
			i+1, livro.Titulo, livro.Autor, livro.Ano)
	}
}
