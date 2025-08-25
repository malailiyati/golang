package nodua

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func WebFetcher(url string, ch chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(rand.Intn(10)+1) * time.Second)
	ch <- fmt.Sprintf("fetchers: %s", url)
}
