package main

import "fmt"

func main() {
	var idade int
	var nome string
	fmt.Print("Digite aqui o seu nome")
	fmt.Scan(&nome)
	fmt.Print("Agora digite a sua idade.")
	fmt.Scan(&idade)
	if idade >= 18 && idade < 60 {
		fmt.Println("Você de maior e novo, vá trabalhar")
	} else if idade >= 60 {
		fmt.Println("Você ta velho, se aposente")
	} else {
		fmt.Println("Você é de menor.")
	}
}
