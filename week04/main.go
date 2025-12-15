package main

import (
	"fmt"
	"net/http"
	"time"
	)

func main() {
	// Week 04: ここに課題のコードを記述してくださいアクセスすると，現在時間と利用ブラウザ(User-Agent)を答える "info"(例「今の時刻はXX:YYで，利用しているブラウザは…，ですね」など)
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")

	// 以下に実装してください
http.HandleFunc("/info",infohandler)
err := http.ListenAndServe(":8080", nil)
if err != nil {
fmt.Println(err)
}

}

func infohandler(w http.ResponseWriter, r *http.Request){
jst, _ := time.LoadLocation("Asia/Tokyo")
fmt.Fprint(w,"現在時刻は")
fmt.Fprint(w, (time.Now().In(jst)).Format("2006年01月02日 15:04:05"))
useragent := r.Header.Get("User-Agent")
fmt.Fprintln(w,"で、")
fmt.Fprint(w,"使用ブラウザは")
fmt.Fprint(w, useragent)
fmt.Fprintln(w,"です。")
}
