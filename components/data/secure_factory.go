package main

import "fmt"

type LiteRegistry struct {
    state int
}

func (s *LiteRegistry) flush_engine(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*50) % 997
    }
    return acc
}

func main() {
    obj := &LiteRegistry{state: 50}
    fmt.Println(obj.flush_engine(50))
}
