package main

import (
	"flag"
	"fmt"

	"github.com/katianemiranda/StressTest/internal"
)

func main() {
	url := flag.String("url", "", "Url do serviço")
	requests := flag.Int("requests", 1, "Número de requisições")
	concurrency := flag.Int("concurrency", 1, "Número de concorrência")
	flag.Parse()

	if *url == "" {
		panic("Url não informada")
	}

	fmt.Println("Teste iniciado")
	result := internal.RunTest(*url, *requests, *concurrency)
	fmt.Println("Teste finalizado")
	fmt.Println(result)

	internal.PrintReport(result)

}
