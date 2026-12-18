package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "demo" {
		fmt.Print(DemoText())
		return
	}
	switch args[0] {
	case "--version":
		fmt.Println(agent + " 1.0.0")
	case "plan":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var p Payload
		if err := json.Unmarshal(data, &p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(Analyze(p), "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(args) > 1 {
			_ = os.WriteFile(args[1], []byte(GraficoSVG()), 0o644)
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: demo | plan <file.json> | grafico [file.svg] | serve | --version")
		os.Exit(2)
	}
}
