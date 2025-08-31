package main

import "fmt"

func nomeVaria() string {
	var nome string
	fmt.Print("Digite aqui o seu nome!")
	fmt.Scan(&nome)
	return nome
}

func main() {
	nome := nomeVaria()
	fmt.Println("Olá como vai seu dia?", nome)
}
