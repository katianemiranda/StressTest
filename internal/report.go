package internal

import "fmt"

func PrintReport(result Result) {
	fmt.Println("\n========== Relatorio ==========")
	fmt.Printf("Total de requisições: %d\n", result.TotalRequests)
	fmt.Printf("Tempo de execução: %s\n", result.Duration)

	//success := result.StatusCount[200]
	fmt.Printf("HTTP 200: %d \n", result.Errors)

	fmt.Println("\nOutros Status:")
	for status, count := range result.StatusCount {
		if status != 200 {
			fmt.Printf("HTTP %d: %d \n", status, count)
		}
	}
	fmt.Println("=================================")

}
