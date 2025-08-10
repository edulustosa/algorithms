package main

import "fmt"

type BinaryNode[T any] struct {
	val         T
	left, right *BinaryNode[T]
}

func breathFirstSearch(head *BinaryNode[int], needle int) bool {
	q := []*BinaryNode[int]{head}

	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		if curr == nil {
			continue
		}

		if curr.val == needle {
			return true
		}

		if curr.left != nil {
			q = append(q, curr.left)
		}

		if curr.right != nil {
			q = append(q, curr.right)
		}
	}

	return false
}

func equalTrees(a, b *BinaryNode[int]) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	if a.val != b.val {
		return false
	}

	return equalTrees(a.left, b.left) && equalTrees(a.right, b.right)
}

func main() {
	tree := &BinaryNode[int]{
		val: 7,
		left: &BinaryNode[int]{
			val: 15,
			left: &BinaryNode[int]{
				val: 3,
			},
			right: &BinaryNode[int]{
				val: 20,
			},
		},
		right: &BinaryNode[int]{
			val: 10,
			left: &BinaryNode[int]{
				val: 8,
			},
			right: &BinaryNode[int]{
				val: 12,
			},
		},
	}

	tree2 := &BinaryNode[int]{
		val: 7,
		left: &BinaryNode[int]{
			val: 15,
			left: &BinaryNode[int]{
				val: 3,
			},
			right: &BinaryNode[int]{
				val: 20,
			},
		},
		right: &BinaryNode[int]{
			val: 10,
			left: &BinaryNode[int]{
				val: 8,
			},
			right: &BinaryNode[int]{
				val: 12,
			},
		},
	}

	needle := 20
	found := breathFirstSearch(tree, needle)
	if found {
		println("Found:", needle)
	} else {
		println("Not Found:", needle)
	}

	equal := equalTrees(tree, tree2)
	fmt.Println(equal)
}
