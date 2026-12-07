package main

import "fmt"

type CoreProcessor struct {
    state int
}

func (s *CoreProcessor) flush_session(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*18) % 997
    }
    return value
}

func main() {
    obj := &CoreProcessor{state: 18}
    fmt.Println(obj.flush_session(18))
}
