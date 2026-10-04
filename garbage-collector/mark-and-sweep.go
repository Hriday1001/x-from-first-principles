package main

import "fmt"

type Stack[T any] struct{
	Push func(T)
	Pop func() T
	Length func() int
}

func MakeStack[T any]() Stack[T] {
	slice := make([]T , 0)
	return Stack[T]{
		Push: func (i T){
			slice = append(slice, i)
		},
		Pop: func() T {
			poppedItem := slice[len(slice)-1];
			slice = slice[:len(slice)-1]
			return poppedItem
		},
		Length: func() int {
			return len(slice)
		},
	}
}

type Object struct{
	Value string
	Refs []*Object
	Marked bool
}

type OS struct{
	Roots []*Object
	Heap []*Object
	MarkedList Stack[*Object]
}

func (os *OS) Allocate(val string) *Object{
	obj := Object{
		Value: val,
		Refs: make([]*Object, 0),
		Marked: false,
	}
	os.Heap = append(os.Heap, &obj)
	return &obj
}

func (os *OS) markRoots(){
	for i:= range(os.Roots) {
		rootNode := os.Roots[i]
		os.MarkedList.Push(rootNode)
		rootNode.Marked = true
	}
}

func (os *OS) mark(){
	for {
		if os.MarkedList.Length() == 0 {
			break;
		}
		obj := os.MarkedList.Pop()
		for i:= range(obj.Refs){
			child := obj.Refs[i]
			if child.Marked == true {
				continue
			}else {
				child.Marked = true
				os.MarkedList.Push(child)
			}
		}
	}
}

func (os *OS) sweep(){
	i := 0
	for _,item := range(os.Heap){
		obj := item
		if obj.Marked == true {
			obj.Marked = false
			os.Heap[i] = obj
			i++
		}else{
			fmt.Printf("Sweeping garbage : %s\n" , obj.Value)
		}
	}
	for j:=i; j<len(os.Heap);j++ {
		os.Heap[j] = nil
	}
	os.Heap = os.Heap[:i];
}

func (os *OS) GarbageCollect(){
	fmt.Println("GC Cycle Start")
	os.markRoots()
	os.mark()
	os.sweep()
	fmt.Println("GC Cycle End")
}


func main(){
	stack := MakeStack[*Object]()
	os := &OS{
		Roots: make([]*Object, 0),
		Heap: make([]*Object, 0),
		MarkedList: stack,
	}

	rootNode := os.Allocate("Root_Node")
	childA := os.Allocate("Child_A")
	childB := os.Allocate("Child_B")
	garbageNode := os.Allocate("Garbage_Node")
	fmt.Printf("Garbage object : %s\n" , garbageNode.Value)

	os.Roots = append(os.Roots, rootNode) 
	rootNode.Refs = append(rootNode.Refs, childA)
	childA.Refs = append(childA.Refs, childB)
	childB.Refs = append(childB.Refs, childA) 

	fmt.Printf("Initial heap size: %d\n", len(os.Heap))

	os.GarbageCollect()

	fmt.Printf("Heap size after GC: %d\n", len(os.Heap))
}