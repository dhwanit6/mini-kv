package main

import "fmt"

func main() {
	s := NewStore()

	s.Set("user:1", "dhwanit")
	s.Set("note:1", "")
	s.Set("user:1", "dhwanit_patel")

	val, ok := s.Get("user:1")
	fmt.Println("user:1 ->", val, ok)

	val, ok = s.Get("note:1")
	fmt.Println("note:1 ->", val, ok)

	val, ok = s.Get("missing")
	fmt.Println("missing ->", val, ok)

	s.Delete("user:1")

	val, ok = s.Get("user:1")
	fmt.Println("after delete user:1 ->", val, ok)
}