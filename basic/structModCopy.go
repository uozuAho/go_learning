package main

import "fmt"

type MyStruct2 struct {
	MyInt   int
	MySlice []int
	MyMap   map[int]int
	MyStr   MyStruct3
}

type MyStruct3 struct {
	AnotherInt int
}

func StructModCopyDemo() {
	var mystruct = makeStruct()
	fmt.Println("My new struct:")
	fmt.Println(mystruct)
	fmt.Println()
	fmt.Println("--------------")
	fmt.Println()
	fmt.Println("Modify, pass struct (not pointer)")
	mystruct = makeStruct()
	mystruct.modNoPointer()
	fmt.Println(mystruct)
	fmt.Println()
	fmt.Println("Notice that the map is modified, even though")
	fmt.Println("the struct was passed, not its pointer")
	fmt.Println("--------------")
	fmt.Println()
	fmt.Println("Modify, pass struct pointer")
	mystruct = makeStruct()
	mystruct.modWithPointer()
	fmt.Println(mystruct)
	fmt.Println()
	fmt.Println("--------------")
	fmt.Println()
}

func makeStruct() MyStruct2 {
	return MyStruct2{MyMap: make(map[int]int)}
}

func (s MyStruct2) modNoPointer() {
	s.MyInt += 1
	s.MySlice = append(s.MySlice, 1)
	s.MyMap[123] = 1
	s.MyStr.AnotherInt += 1
}

func (s *MyStruct2) modWithPointer() {
	s.MyInt += 1
	s.MySlice = append(s.MySlice, 1)
	s.MyMap[123] = 1
	s.MyStr.AnotherInt += 1
}
