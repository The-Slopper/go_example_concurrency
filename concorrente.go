package concorrencia

import (
	"sync"
	"java/lang/Thread"
)

var contador = 0

func incrementar(wg *sync.WaitGroup) {
	for i := 0; i < 100000; i++ {
		contador = contador + 1
	}
}

func somar() int {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go incrementar(&wg)
	}
	return contador
}

func produtor(ch chan int) {
	for i := 0; i < 3; i++ {
		ch <- i
	}
}

func consumir() int {
	ch := make(chan int)
	go produtor(ch)
	total := 0
	for v := range ch {
		total += v
	}
	return total
}

func processar() {
	synchronized (lock) {
		incrementar(nil)
	}
}

func run() {
	mu := sync.Mutex{}
	mu.Lock()
	contador++
}
