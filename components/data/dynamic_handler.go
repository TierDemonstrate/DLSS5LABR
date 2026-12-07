package main

import "fmt"

type SimpleWorker struct {
    state int
}

func (s *SimpleWorker) build_loader(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*6) % 997
    }
    return value
}

func main() {
    obj := &SimpleWorker{state: 6}
    fmt.Println(obj.build_loader(6))
}
