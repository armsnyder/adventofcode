package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"text/template"
	"time"
)

const year = 2026

var args struct {
	day   int
	part2 bool
}

var solvers = make(map[int]func(input string, part2 bool) any)

func main() {
	flag.IntVar(&args.day, "day", 0, "")
	flag.IntVar(&args.day, "d", 0, "")
	flag.BoolVar(&args.part2, "part2", false, "")
	flag.BoolVar(&args.part2, "2", false, "")
	flag.Parse()

	if args.day == 0 {
		_, _, args.day = time.Now().Date()
	}

	initCode()

	input := getOrDownloadInput()
	result := solvers[args.day](input, args.part2)

	fmt.Println(result)
}

func initCode() {
	files := map[string]string{
		fmt.Sprintf("%02d.go", args.day):      "templates/day.go.tmpl",
		fmt.Sprintf("%02d_test.go", args.day): "templates/test.go.tmpl",
	}

	templates, err := template.ParseFiles(slices.Collect(maps.Values(files))...)
	if err != nil {
		panic(err)
	}

	var buf bytes.Buffer

	for k, v := range files {
		if _, err := os.Stat(k); errors.Is(err, os.ErrNotExist) {
			buf.Reset()
			if err := templates.ExecuteTemplate(&buf, filepath.Base(v), struct{ Day int }{Day: args.day}); err != nil {
				panic(err)
			}
			if err := os.WriteFile(k, buf.Bytes(), 0o600); err != nil {
				panic(err)
			}
		}
	}
}

func getOrDownloadInput() string {
	fname := fmt.Sprintf("inputs/%02d.txt", args.day)

	b, err := os.ReadFile(fname)
	if err == nil {
		return string(b)
	}

	session, err := os.ReadFile("session.txt")
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, args.day), http.NoBody)
	if err != nil {
		panic(err)
	}

	req.AddCookie(&http.Cookie{Name: "session", Value: string(bytes.TrimSpace(session))})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}

	if resp.StatusCode != 200 {
		panic(resp.Status)
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, resp.Body); err != nil {
		panic(err)
	}

	if err := os.WriteFile(fname, buf.Bytes(), 0o600); err != nil {
		panic(err)
	}

	return buf.String()
}
