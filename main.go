package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	firstName := []string{
		"ajis", "marko", "udin", "sultan",
	}
	lastName := []string{
		"maulana", "murka", "aeo", "sudin",
	}

	var unameRes []string
	for _, d := range firstName {
		for _, b := range lastName {
			random := rand.Intn(300)
			unameRes = append(unameRes, strings.ToLower(d+b)+""+strconv.Itoa(random))
		}
	}

	for _, r := range unameRes {
		fmt.Println(r)
	}
}
