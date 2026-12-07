package main

import "fmt"

type AsyncCache struct {
    state int
}

func (s *AsyncCache) run_service(count int) int {
    value := 0
    for i := 0; i < count; i++ {
        value += (s.state + i*91) % 997
    }
    return value
}

func main() {
    obj := &AsyncCache{state: 91}
    fmt.Println(obj.run_service(91))
}
