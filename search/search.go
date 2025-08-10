package main

import "math"

func binarySearch(list []int, n int) int {
	start := 0
	end := len(list) - 1

	for start <= end {
		middle := int((start + end) / 2)
		curr := list[middle]

		if n == curr {
			return middle
		} else if curr < n {
			start = middle + 1
		} else {
			end = middle - 1
		}
	}

	return -1
}

func twoCrystalBalls(floors []bool) int {
	sqrtFloors := int(math.Sqrt(float64(len(floors))))

	for i := 0; i < len(floors); i += sqrtFloors {
		isItBreak := floors[i]

		if isItBreak {
			for j := i - sqrtFloors; j < i; j++ {
				if floors[j] {
					return j
				}
			}
			return i
		}
	}

	return -1
}

func main() {
	println(binarySearch([]int{1, 2, 3}, 3))
	println(twoCrystalBalls([]bool{false, false, false, false, false, false, true, true, true, true}))
}
