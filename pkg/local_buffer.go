package main

import "fmt"

type StreamEngine struct {
    state int
}

func (s *StreamEngine) collect_buffer(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*60) % 997
    }
    return count
}

func main() {
    obj := &StreamEngine{state: 60}
    fmt.Println(obj.collect_buffer(60))
}
