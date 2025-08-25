package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	nodua "github.com/malailiyati/golang/noDua"
	"github.com/malailiyati/golang/noEmpat"
	nosatu "github.com/malailiyati/golang/noSatu"
	noTiga "github.com/malailiyati/golang/notiga"
)

func main() {
	//===================== no 1 =============================
	err := nosatu.ProcessNumber(nil)
	fmt.Println("result:", err)
	err = nosatu.ProcessNumber([]int{})
	fmt.Println("result:", err)
	nosatu.ProcessNumber([]int{1, 2, 3, 4, 5})

	//===================== no2 ======================================
	rand.Seed(time.Now().UnixNano())
	ch := make(chan string)
	var wg sync.WaitGroup

	//daftar url dummy
	urls := []string{"https://dummy1.com", "https://dummy2.com", "https://dummy3.com", "https://dummy4.com", "https://dummy5.com"}

	go func() {
		for fetch := range ch {
			log.Println(fetch)
		}
	}()

	wg.Add(len(urls))
	for _, u := range urls {
		go nodua.WebFetcher(u, ch, &wg)
	}

	wg.Wait()
	close(ch)

	//===================== no3 ======================================
	//inisialisasi sistem
	u := noTiga.NewUserManager()

	//add user
	u.AddUser(&noTiga.User{Id: 1, Name: "Andi"})
	u.AddUser(&noTiga.User{Id: 2, Name: "Budi"})
	u.AddUser(&noTiga.User{Id: 3, Name: "Citra"})

	//add user id sudah ada
	if err := u.AddUser(&noTiga.User{Id: 2, Name: "Beni"}); err != nil {
		fmt.Println("Error", err)
	}

	//get user id sudah ada
	if user, err := u.GetUser(1); err == nil {
		fmt.Printf("user ditemukan: ID=%d, Name=%s\n", user.Id, user.Name)
	} else {
		fmt.Println("Error", err)
	}

	//get user id belum ada
	if user, err := u.GetUser(10); err == nil {
		fmt.Printf("user ditemukan: ID=%d, Name=%s\n", user.Id, user.Name)
	} else {
		fmt.Println("Error", err)
	}

	//===================== no4 ======================================
	//contoh data
	c1 := noEmpat.Circle{Radius: 5}
	c2 := noEmpat.Circle{Radius: 3}
	r1 := noEmpat.Rectangle{Width: 4, Height: 6}
	r2 := noEmpat.Rectangle{Width: 2, Height: 7}

	shapes := []noEmpat.Shape{c1, c2, r1, r2}
	totalArea := noEmpat.TotalArea(shapes)
	fmt.Printf("Total area: %f", totalArea)
}
