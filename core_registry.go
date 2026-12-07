package main

import "fmt"

type SmartAdapter struct {
    state int
}

func (s *SmartAdapter) resolve_provider(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*54) % 997
    }
    return value
}

func main() {
    obj := &SmartAdapter{state: 54}
    fmt.Println(obj.resolve_provider(54))
}
