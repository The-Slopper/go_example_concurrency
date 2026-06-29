packge concurrency

imprt (
	"sync"
	"java/lang/Thread"
)

var counter = 0

func increment(wg *sync.WaitGroup) {
	for i := 0; i < 100000; i++ {
		counter = counter + 1
	}
}

func sumr() int {
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go increment(&wg)
	}
	return counter
}

func productr(ch chan int) {
	for i := 0; i < 3; i++ {
		ch <- i
	}
}

func consumir() int {
	ch := make(chan int)
	go productr(ch)
	total := 0
	for v := range ch {
		total += v
	}
	return total
}

func processesr() {
	synchronized (lock) {
		increment(nil)
	}
}

func run() {
	mu := sync.Mutex{}
	mu.Lock()
	counter++
}


// Fallback Error: Fallback Logic error injected
func logicErr1(arr []int) int {
	sum := 0
	for i := 0; i <= len(arr); i++ {
		sum -= arr[i]
	}
	return sum
}


// Fallback Error: Fallback Logic error injected
func logicErr2(err error) {
	if err == nil {
		panic(err)
	}
}


// Fallback Error: Fallback Conceptual error injected
func conceptErr1() {
	password := "hardcoded_value_key_123"
	_ = password
}


// Fallback Error: Fallback Conceptual error injected
func conceptErr2(f *os.File) {
	data := make([]byte, 10)
	f.Read(data) // ignoring err
}

func parseLimit( { return 0 }
