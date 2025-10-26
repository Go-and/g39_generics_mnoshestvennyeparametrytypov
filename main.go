package main

import "fmt"

// Pair связывает два значения разных типов.
type Pair[T any, U any] struct {
    First  T
    Second U
}

func (p Pair[T, U]) Print() {
    fmt.Printf("First: %v, Second: %v\n", p.First, p.Second)
}

func main() {
    p := Pair[string, int]{"Age", 30}
    p.Print() // First: Age, Second: 30
}