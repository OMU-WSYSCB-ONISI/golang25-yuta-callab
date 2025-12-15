package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
)

const saveFile = "public/memo.txt" // データファイルの保存先

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {
	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}

	htmlText := html.EscapeString(string(text))

	s := `<html>
	<style>
	textarea { width:99%; height:200px; }
	input[type=text] { width:300px; }
	</style>
	<form method="get" action="/mwrite">
	<p>メモ：</p>
	<textarea name="text">` + htmlText + `</textarea>
	<p>署名：</p>
	<input type="text" name="name" />
	<br><br>
	<input type="submit" value="保存" />
	</form>
	</html>`

	w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	if len(r.Form["text"]) == 0 {
		w.Write([]byte("フォームから投稿してください。"))
		return
	}

	text := r.Form["text"][0]
	name := "匿名"
	if len(r.Form["name"]) > 0 && r.Form["name"][0] != "" {
		name = r.Form["name"][0]
	}
	saveText := text + "\n\n---\n署名：" + name

	os.WriteFile(saveFile, []byte(saveText), 0644)
	fmt.Println("save:", saveText)

	http.Redirect(w, r, "/memo", 301)
}
