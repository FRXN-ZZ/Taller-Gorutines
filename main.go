package main

import "fmt"

func maximo(numeros []int, canal chan int) {
	max := numeros[0]
	for _, n := range numeros {
		if n > max {
			max = n
		}
	}
	canal <- max
}

func producto(numeros []int, canal chan int) {
	resultado := 1
	for _, n := range numeros {
		resultado *= n
	}
	canal <- resultado
}

func contarPares(numeros []int, canal chan int) {
	cantidad := 0
	for _, n := range numeros {
		if n%2 == 0 {
			cantidad++
		}
	}
	canal <- cantidad
}

func main() {
	numeros := []int{3, 8, 5, 12, 7, 4, 9}

	canalMax := make(chan int)
	canalProd := make(chan int)
	canalPares := make(chan int)

	go maximo(numeros, canalMax)
	go producto(numeros, canalProd)
	go contarPares(numeros, canalPares)

	resMax := <-canalMax
	resProd := <-canalProd
	resPares := <-canalPares

	fmt.Println("Lista:", numeros)
	fmt.Println("Máximo:", resMax)
	fmt.Println("Producto:", resProd)
	fmt.Println("Cantidad de pares:", resPares)
}