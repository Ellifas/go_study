package util

func MaiorNumero(numeros []int) int {
	maior := numeros[0]
	for _, n := range numeros {
		if n > maior {
			maior = n
		}
	}
	return maior
}

func MenorNumero(numeros []int) int {
	menor := numeros[0]
	for _, n := range numeros {
		if n < menor {
			menor = n
		}
	}
	return menor
}

func SomaNumeros(numeros []int) int {
	soma := 0
	for _, n := range numeros {
		soma += n
	}
	return soma
}
