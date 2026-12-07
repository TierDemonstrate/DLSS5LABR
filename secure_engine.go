package main

import "fmt"

type BatchLoader struct {
    state int
}

func (s *BatchLoader) run_registry(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*24) % 997
    }
    return value
}

func main() {
    obj := &BatchLoader{state: 24}
    fmt.Println(obj.run_registry(24))
}
