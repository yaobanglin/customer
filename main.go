package main

import (
	"sync"
)

func main() {
	group := sync.WaitGroup{}
	group.Add(1)
	group.Wait()
}
