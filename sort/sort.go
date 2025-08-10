package main

import "fmt"

type Node[T any] struct {
	next *Node[T]
	prev *Node[T]
	val  T
}

type LinkedList[T any] struct {
	head, tail *Node[T]
	length     int
}

func (l *LinkedList[T]) Push(items ...T) {
	if len(items) == 0 {
		panic("must have at least one item")
	}

	for _, v := range items {
		if l.tail == nil {
			l.head = &Node[T]{val: v}
			l.tail = l.head
		} else {
			l.tail.next = &Node[T]{val: v, prev: l.tail}
			l.tail = l.tail.next
		}
		l.length++
	}
}

func (l *LinkedList[T]) Prepend(items ...T) {
	if len(items) == 0 {
		panic("must have at least one item")
	}

	for _, v := range items {
		if l.head == nil {
			l.head = &Node[T]{val: v}
			l.tail = l.head
		} else {
			tmp := l.head
			l.head = &Node[T]{val: v, next: tmp}
			tmp.prev = l.head
		}
		l.length++
	}
}

func (l *LinkedList[T]) InsertAt(index int, v T) {
	if index > l.length+1 || index < 0 {
		panic("list index out of bounds")
	}

	node := l.head
	for range index - 1 {
		node = node.next
	}

	item := &Node[T]{val: v}
	if node == nil {
		l.head = item
		l.tail = item
	}

	prox := node.next
	node.next = item
	prox.prev = item
	item.next = prox
	item.prev = node

	l.length++
}

func (l *LinkedList[T]) At(index int) T {
	if index > l.length-1 {
		panic("list index out of bounds")
	}

	v := l.head
	for range index {
		v = v.next
	}

	return v.val
}

func (l *LinkedList[T]) Pop() T {
	v := l.tail.val
	l.tail = l.tail.prev

	l.length--
	return v
}

func (l LinkedList[T]) String() string {
	var display string

	v := l.head
	for i := range int(l.length) {
		if i+1 < int(l.length) {
			display += fmt.Sprintf("%v => ", v.val)
		} else {
			display += fmt.Sprintf("%v", v.val)
		}
		v = v.next
	}

	return display
}

func main() {
	list := LinkedList[int]{}
	list.Push(1, 2, 3, 4, 6, 84, 7482, 728, 1_000_000_000_000_0)

	list.Prepend(55, 45, 11)

	list.InsertAt(3, 90)

	fmt.Println(list)
}
