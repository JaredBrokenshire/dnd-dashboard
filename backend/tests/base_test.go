package tests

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

	code := m.Run()
	os.Exit(code)
}
