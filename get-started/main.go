package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func main() {
	// Step 1
	// fmt.Println("Hello, World!")

	// Step 2
	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprintf(w, "<h1>Hello, World!</h1>")
	// })

	// Step 3
	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	if r.FormValue("q") != "" {
	// 		fmt.Fprintf(
	// 			w,
	// 			`
	// 			<body>
	// 				<h1>Hello, %s</h1>
	// 			</body>
	// 			`, r.FormValue("q"))
	// 		return
	// 	}
	// 	fmt.Fprintf(w, `
	// 	<body>
	// 		<form>
	// 			<label>Enter your name:</label>
	// 			<input name="q" />
	// 			<button type="submit">Submit</button>
	// 		</form>
	// 	</body>
	// 	`)
	// })

	// Step 4
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			count, _ := strconv.Atoi(r.FormValue("counter"))
			count++
			fmt.Fprintf(w, `
			<body>
				<form action="/" method="POST">
					<label>Counter</label>
					<input name="counter" value="%d" readonly />
					<button type="submit">Add</button>
				</form>
				<a href="/">Reset</a>
			</body>
			`, count)
			return
		}
		fmt.Fprint(w, `
			<body>
				<form action="/" method="POST">
					<label>Counter</label>
					<input name="counter" value="0" readonly />
					<button type="submit">Add</button>
				</form>
			</body>
			<a href="/">Reset</a>
			`)
	})
	http.ListenAndServe(":80", nil)
}
