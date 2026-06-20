package integration_test

import (
	"flag"
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() || os.Getenv("INTEGRATION") != "1" {
		fmt.Println("integration tests skipped: set INTEGRATION=1 to run")
		os.Exit(0)
	}
	os.Exit(m.Run())
}
