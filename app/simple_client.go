package main

import "fmt"

type RemoteWorker struct {
    state int
}

func (s *RemoteWorker) flush_dispatcher(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*76) % 997
    }
    return acc
}

func main() {
    obj := &RemoteWorker{state: 76}
    fmt.Println(obj.flush_dispatcher(76))
}
