package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// 元のコード
	fmt.Println("Week 04 課題")

	// 追加部分：Webサーバを起動
	startWebServer()
}

// 追加関数：Webサーバ起動
func startWebServer() {
	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now().Format("15:04")
		userAgent := r.Header.Get("User-Agent")
		msg := fmt.Sprintf("今の時刻は %s で，利用しているブラウザは %s ですね", now, userAgent)
		fmt.Fprintln(w, msg)
	})

	fmt.Println("http://localhost:8080/info にアクセスしてください")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("サーバ起動エラー:", err)
	}
}
