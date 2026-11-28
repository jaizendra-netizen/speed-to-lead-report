// Command speed-to-lead-report reads lead_created,first_touch rows from a CSV (or stdin) and prints response-time stats.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	speed "github.com/jaizendra-netizen/speed-to-lead-report"
)

func main() {
	sla := flag.Float64("sla", 5, "response target in minutes")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: speed-to-lead-report [-sla 5] [leads.csv]   (CSV columns: lead_created,first_touch in RFC 3339; reads stdin if no file)\nMore: https://www.onegtmlab.dev/glossary/speed-to-lead")
	}
	flag.Parse()
	var in io.Reader = os.Stdin
	if flag.NArg() > 0 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer f.Close()
		in = f
	}
	r, err := speed.FromCSV(in, *sla)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Print(r)
}
