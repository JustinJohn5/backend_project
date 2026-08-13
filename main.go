package main

import (
	"fmt"
)
type student struct{
	Name int
	Age int
	Email string
}

func (s *student)AddStudent()
func main() {
	s := make([]int, 0, 1)
	oldCap := cap(s)
	for i := 0; i < 8; i++ {
		s = append(s, i)
		newCap := cap(s)
		if oldCap < newCap {
			fmt.Printf("cap:=%d=>%d\n", oldCap, newCap)
		}
		oldCap = newCap
	}
}
