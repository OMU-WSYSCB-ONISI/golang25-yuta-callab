package main

import (
"fmt"
"net/http"
"runtime"
"strconv"
"strings"
)

func main() {
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 06 課題")

	// 以下に実装してください
	fmt.Printf("Go version: %s\n", runtime.Version())

http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/ave",avehandler)


	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func avehandler(w http.ResponseWriter,r *http.Request){
	var sum,tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
    tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
    var bunpu [10]int
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
		if tt<10{
            bunpu[0]++
		}else if tt<20{
            bunpu[1]++
		}else if tt<30{
			bunpu[2]++
		}else if tt<40{
            bunpu[3]++
		}else if tt<50{
            bunpu[4]++
		}else if tt<60{
            bunpu[5]++
		}else if tt<70{
            bunpu[6]++
		}else if tt<80{
            bunpu[7]++
		}else if tt<90{
            bunpu[8]++
		}else {
            bunpu[9]++
		}
	}
	ave := float64(sum)/float64(len(tokuten))
	fmt.Fprint(w,"平均値は")
	fmt.Fprintln(w, ave)
fmt.Fprintln(w,"分布は")
for i := range bunpu{
fmt.Fprint(w,i*10)
fmt.Fprint(w,"点台:")
fmt.Fprintln(w,bunpu[i])
}

}

