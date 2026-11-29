package main

import (
	"fmt"
	"time"
)

type Site struct {
	Name  string
	Delay time.Duration
}

func check(result chan string, site Site) {
	time.Sleep(site.Delay)
	fmt.Println(site.Name, "ok")

	result <- site.Name
}

func main() {
	result := make(chan string)
	site := []Site{
		Site{"Google", 300 * time.Millisecond},
		Site{"Yandex", 400 * time.Millisecond},
		Site{"Microsoft", 100 * time.Millisecond},
		Site{"Amazon", 200 * time.Millisecond},
	}

	for _, site := range site {
		go check(result, Site{site.Name, site.Delay})
		fmt.Println(<-result)
	}
}
