package main

import (
	"fmt"
)

func main() {
	var s = []string{"1", "2", "3"}
	fmt.Println(cap(s))
	modifySlice(s)
	fmt.Println(s) //3 2 3
}

func modifySlice(i []string) {
	i[0] = "3" // 3 2 3
	fmt.Println(cap(i))
	i = append(i, "4") // 3 2 3 4    len = 4, cap = 6
	fmt.Println(cap(i))

	i[1] = "5"         // 3 5 3 4    len = 4, cap = 6
	i = append(i, "6") // 3 5 3 4 6  len =  5, cap = 6
}
