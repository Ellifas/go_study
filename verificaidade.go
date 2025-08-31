package main

import "fmt"

func main() {
	var idade int
	fmt.Println("Digite a sua idade:")
	fmt.Scan(&idade)

	if idade >= 18 && idade < 60 {
		fmt.Println("Você é maior de idade.")
	} else if idade >= 60 {
		fmt.Println("Você é velho.")
	} else {
		fmt.Println("Guri vei")
	}
}
