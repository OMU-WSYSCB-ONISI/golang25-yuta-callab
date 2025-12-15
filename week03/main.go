package main

import (
	"fmt"
	"math/rand"
	"time"
    "net/http"
)

func main() {
	// Week 03: ここに課題のコードを記述してください　
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 03 課題")

	// 以下に実装してください
	http.HandleFunc("/webfortune",webfortune)
    err := http.ListenAndServe(":8080", nil)
	if err != nil {
    fmt.Println(err)
}

}
func webfortune(w http.ResponseWriter, r *http.Request){
seed :=time.Now().UnixNano()
d :=rand.New(rand.NewSource(seed))
lacknum :=d.Intn(4)
switch lacknum {
    case 0:
        fmt.Fprintf(w, "大吉です")
    case 1:
        fmt.Fprintf(w, "中吉です")
    case 2:
        fmt.Fprintf(w, "小吉です")
    case 3:
        fmt.Fprintf(w, "凶です")
    }
}
