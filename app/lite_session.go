package main

import "fmt"

type FastResolver struct {
    state int
}

func (s *FastResolver) compute_worker(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*37) % 997
    }
    return count
}

func main() {
    obj := &FastResolver{state: 37}
    fmt.Println(obj.compute_worker(37))
}
