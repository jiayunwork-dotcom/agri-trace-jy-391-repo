package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"agri-trace/internal/graph"
	"agri-trace/internal/trace"
	"agri-trace/internal/validate"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "agri-trace:", err)
		os.Exit(2)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("agri-trace", flag.ContinueOnError)
	input := fs.String("input", "", "path to chain records (default stdin)")
	batch := fs.String("batch", "", "batch id to trace to origin")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var r *os.File
	if *input == "" {
		r = os.Stdin
	} else {
		f, err := os.Open(*input)
		if err != nil {
			return fmt.Errorf("open input: %w", err)
		}
		defer f.Close()
		r = f
	}
	records, err := readRecords(r)
	if err != nil {
		return fmt.Errorf("read records: %w", err)
	}
	g, err := graph.Build(records)
	if err != nil {
		return fmt.Errorf("build graph: %w", err)
	}

	var b strings.Builder
	if issues := validate.Run(g); issues != nil {
		b.WriteString("# Validation issues\n")
		for _, i := range issues {
			fmt.Fprintf(&b, "- [%s] %s\n", i.Kind, i.Detail)
		}
		b.WriteString("\n")
	} else {
		b.WriteString("# Validation: OK\n\n")
	}

	if *batch != "" {
		chain, err := trace.ToOrigin(g, *batch)
		if err != nil {
			return fmt.Errorf("trace %s: %w", *batch, err)
		}
		fmt.Fprintf(&b, "Trace %s -> origin:\n", *batch)
		for i, id := range chain {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, id)
		}
	}
	fmt.Print(b.String())
	return nil
}

func readRecords(r *os.File) ([]graph.Node, error) {
	var out []graph.Node
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) != 5 {
			return nil, fmt.Errorf("line %d: expected 5 fields, got %d", lineNo, len(parts))
		}
		out = append(out, graph.Node{
			ID:       strings.TrimSpace(parts[0]),
			Stage:    strings.TrimSpace(parts[1]),
			ParentID: strings.TrimSpace(parts[2]),
			Location: strings.TrimSpace(parts[3]),
			Time:     strings.TrimSpace(parts[4]),
		})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
