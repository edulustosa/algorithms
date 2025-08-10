package main

import (
	"fmt"
	"math/rand"
)

// Move todos os itens que são menores que o pivot para o ínicio e depois
// move o pivot para a frente dele deixando os menores atrás e os maiores na frente
// e a partir do pivot é possível criar novos ponteiros para os valores maiores e menores
// para fazer a recursão qs
func partition(arr []int, low, high int) int {
	pivot := arr[high]

	pivotIdx := low - 1
	for i := low; i < high; i++ {
		if arr[i] <= pivot {
			pivotIdx++
			tmp := arr[i]
			arr[i] = arr[pivotIdx]
			arr[pivotIdx] = tmp
		}
	}

	pivotIdx++
	arr[high] = arr[pivotIdx]
	arr[pivotIdx] = pivot

	return pivotIdx
}

func qs(arr []int, low, high int) {
	if low >= high {
		return
	}

	pivotIdx := partition(arr, low, high)
	// A partir daqui todos que estão na frente do pivot são maiores que ele e todos atrás são menores
	// você faz uma recursão para ordena-los
	qs(arr, low, pivotIdx-1)
	qs(arr, pivotIdx+1, high)
}

func quicksort(arr []int) {
	qs(arr, 0, len(arr)-1)
}

func main() {
	arr := make([]int, 7)
	for i := range arr {
		arr[i] = rand.Intn(1000)
	}

	quicksort(arr)
	fmt.Println(arr)
}
