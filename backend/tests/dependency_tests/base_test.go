package dependency_tests

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	utc, err := time.LoadLocation("UTC")
	if err != nil {
		panic(err)
	}
	time.Local = utc

	// Run the test
	code := m.Run()

	os.Exit(code)
}
