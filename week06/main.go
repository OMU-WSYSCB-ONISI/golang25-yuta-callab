package main

import (
"fmt"
"net/http"
"runtime"
"strconv"
)

func main() {
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 06 課題")

	// 以下に実装してください
	fmt.Printf("Go version: %s\n", runtime.Version())

http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/BMI",BMIhandler)


	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func BMIhandler(w http.ResponseWriter,r *http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
weight, _ := strconv.Atoi(r.FormValue("weight"))
height, _ := strconv.Atoi(r.FormValue("height"))
bmi := float64(weight) / ((float64(height)/100) *(float64(height)/100))
fmt.Fprintf(w, "<p>BMIは %.2f です</p>", bmi)
}
