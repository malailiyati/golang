package nosatu

import (
	"errors"
	"fmt"
	"log"
)

func ProcessNumber(numbers []int) (err error) {
	//menangani panic
	defer func() {
		r := recover()
		if r != nil {
			log.Printf("panic: %v", r)
		}
	}()
	//kalau nill
	if numbers == nil {
		return errors.New("No data provided")
	}
	//kalau kosong
	if len(numbers) == 0 {
		panic("empaty list provided")
	}
	//input valid
	for _, num := range numbers {
		fmt.Println(num * 2)
	}
	return nil
}
