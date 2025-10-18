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
	fmt.Println("Naive copy + modify:")
	mystruct = makeStruct()
	fmt.Println("original:")
	fmt.Println(mystruct)
	copy := mystruct.naiveCopy()
	fmt.Println("copy:")
	fmt.Println(copy)
	fmt.Println()
	fmt.Println("modify copy...")
	copy.modWithPointer()
	fmt.Println("original:")
	fmt.Println(mystruct)
	fmt.Println("copy:")
	fmt.Println(copy)
	fmt.Println()
	fmt.Println("Modifying the copy affects the original's map, as")
	fmt.Println("the map points to the same data. Primitive fields are")
	fmt.Println("copied on assign (in naiveCopy)")
	fmt.Println("--------------")
	fmt.Println()
	fmt.Println("Deep copy + modify:")
	mystruct = makeStruct()
	mystructPtr := &mystruct
	fmt.Println("original:")
	fmt.Println(mystruct)
	copy = mystruct.deepCopy()
	copy2 := mystructPtr.deepCopy()
	fmt.Println("copies:")
	fmt.Println(copy)
	fmt.Println(copy2)
	fmt.Println()
	fmt.Println("modify copies...")
	copy.modWithPointer()
	copy2.modWithPointer()
	fmt.Println("original:")
	fmt.Println(mystruct)
	fmt.Println("copies:")
	fmt.Println(copy)
	fmt.Println(copy2)
	fmt.Println()
	fmt.Println("Even though copy2 was made from a pointer, the")
	fmt.Println("copy is safe, in the copy method, go dereferences")
	fmt.Println("passed pointers and copies the underlying value")
	fmt.Println("--------------")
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

func (s MyStruct2) naiveCopy() MyStruct2 {
	s2 := s
	return s2
}

func (s MyStruct2) deepCopy() MyStruct2 {
	s2 := s
	s2.MyMap = make(map[int]int)
	for key := range s.MyMap {
		s2.MyMap[key] = s.MyMap[key]
	}
	return s2
}
