// Run one scenario with the VedAstro Go SDK.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	vedastro "github.com/VedAstro/VedAstro.Go"
)

type scenario struct {
	Parameters map[string]any
	Show       []string
}

func main() {
	var config struct {
		Method    string
		Scenarios map[string]scenario
	}
	data, err := os.ReadFile("scenarios.json")
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatal(err)
	}
	if len(os.Args) != 2 {
		log.Fatal("Pass a scenario name from the README.")
	}
	sample, ok := config.Scenarios[os.Args[1]]
	if !ok {
		log.Fatal("Choose a scenario from the README.")
	}
	client := vedastro.NewClient("", vedastro.WithTimeout(30*time.Second))
	value, err := client.Call(context.Background(), config.Method, sample.Parameters)
	if err != nil {
		log.Fatal(err)
	}
	result, ok := value.(map[string]any)
	if !ok {
		log.Fatal("Expected a result object.")
	}
	excerpt := make(map[string]any)
	for _, field := range sample.Show {
		if value, ok := result[field]; ok {
			excerpt[field] = value
		}
	}
	output, err := json.MarshalIndent(excerpt, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
