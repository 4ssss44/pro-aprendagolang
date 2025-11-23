package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aprendagolang/count-word/words"
)

var (
	file   string
	filter string
)

func init() {
	flag.StringVar(&file, "file", "", "arquivo com o texto")
	flag.StringVar(&filter, "filter", "", "filtra pela palavra")
	flag.Parse()
}

func main() {
	if file == "" {
		panic("missing file")
	}

	content, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}

	c := words.Count(string(content), filter)

	fmt.Println("total:", c)
}
