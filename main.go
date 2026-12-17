
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1260 1.0.0")
	case "demo":
		fmt.Print(DemoText())
	case "analyze":
		path := "exemplo/contratos.json"
		if len(args) > 1 {
			path = args[1]
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		r := Analyze(in)
		fmt.Printf("contracts %d total %.2f active %.2f expiring60 %d expired %d average %.2f largest %s\n",
			r.Summary.Contracts, r.Summary.TotalValue, r.Summary.ActiveValue, r.Summary.Expiring60, r.Summary.Expired, r.Summary.Average, r.Largest)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println("wrote", path)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1260 [demo|analyze <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
