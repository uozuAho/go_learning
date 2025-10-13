package main

import "fmt"

func main() {
	structPtrExample()
}

type MyStruct struct {
	X int
}

func (ms MyStruct) Update() {
	ms.X += 1
}

func (ms *MyStruct) UpdatePtr() {
	ms.X += 1
}

type MyNestedStruct struct {
	s MyStruct
}

func (ms MyNestedStruct) Update() {
	ms.s.X += 1
}

func (ms *MyNestedStruct) UpdatePtr() {
	ms.s.X += 1
}

func structPtrExample() {
	s := MyStruct{X: 1}
	fmt.Println("s: mystruct = ", s)

	s.X = 2
	fmt.Println("s.X = 2       ", s)

	s.Update()
	fmt.Println("s.Update()    ", s)

	s.UpdatePtr()
	fmt.Println("s.UpdatePtr() ", s)

	ns := MyNestedStruct{s: MyStruct{X: 1}}
	fmt.Println("ns: MyNestedStruct =  ", ns)

	ns.s.X = 2
	fmt.Println("ns.s.X = 2            ", ns)

	ns.Update()
	fmt.Println("ns.Update()           ", ns)

	ns.UpdatePtr()
	fmt.Println("ns.UpdatePtr()        ", ns)
}
