package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Week 03 課題（Web おみくじ）")

	http.HandleFunc("/webfortune", fortuneHandler)

	// Codespacesでは8080が標準
	port := "8080"
	fmt.Println("Server running at http://localhost:" + port)
	http.ListenAndServe(":"+port, nil)
}

// Webおみくじ
func fortuneHandler(w http.ResponseWriter, r *http.Request) {
	fortunes := []string{"大吉", "中吉", "吉", "末吉", "凶"}

	// 毎回違う結果にする
	rand.Seed(time.Now().UnixNano())
	result := fortunes[rand.Intn(len(fortunes))]

	message := fmt.Sprintf("今の運勢は %s です！", result)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, message)
}
