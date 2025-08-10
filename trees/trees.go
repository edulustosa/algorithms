package main

type BinaryNode[T any] struct {
	val         T
	left, right *BinaryNode[T]
}

func walk(curr *BinaryNode[int], path []int) []int {
	if curr == nil {
		return path
	}

	path = append(path, curr.val)

	walk(curr.left, path)
	walk(curr.right, path)

	return path
}

func walkInOrder(curr *BinaryNode[int], path []int) []int {
	if curr == nil {
		return path
	}

	walk(curr.left, path)
	path = append(path, curr.val)
	walk(curr.right, path)

	return path
}

func preOrderSearch(head *BinaryNode[int]) []int {
	return walk(head, []int{})
}

func inOrderSearch(head *BinaryNode[int]) []int {
	return walkInOrder(head, []int{})
}

func main() {
}
