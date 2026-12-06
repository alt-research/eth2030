// bogota3-workload creates fresh public bootstrap artifacts and transactions
// signed by the actual pinned SDK, for local native-node qualification.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	out := flag.String("out", "", "new output directory")
	rootSlot := flag.Uint64("root-slot", 7, "slot assigned to the publish-root workload block")
	flag.Parse()
	if *out == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "require --out NEW_DIRECTORY")
		os.Exit(1)
	}
	if err := generate(*out, *rootSlot); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
