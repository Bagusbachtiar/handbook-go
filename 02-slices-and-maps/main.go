package main

import "fmt"

func main() {
	//Slice
	endpoints := []string {"/login", "/notes", "/login", "/health", "/notes", "/login"}

	endpoints = append(endpoints, "/notes")
	//maps
	hitCounts := make(map[string]int)

	for _, path := range endpoints {
		hitCounts[path]++
	}

	pathCount, exists := hitCounts["/notes"]
	if exists {
		fmt.Println("Path /notes exists with count:", pathCount)
	}

	fmt.Println("full count is",hitCounts)
}