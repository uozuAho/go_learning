package main

import "fmt"

func ArrayVsSlice() {
	primes_arr := [6]int{2, 3, 5, 7, 11, 13}
	pslice := primes_arr[1:2]

	fmt.Println("primes array:", primes_arr)
	fmt.Println("pslice:      ", pslice)
	fmt.Println("")

	fmt.Println("pslice[0] = -1")
	pslice[0] = -1
	fmt.Println("primes array:", primes_arr)
	fmt.Println("pslice:      ", pslice)

	new_primes_slice := []int{2, 3, 5, 7, 11, 13}
	pslice = new_primes_slice[1:2]

	fmt.Println("primes slice:", new_primes_slice)
	fmt.Println("pslice:      ", pslice)
	fmt.Println("")
}
