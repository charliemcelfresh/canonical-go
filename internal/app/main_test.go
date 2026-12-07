package app_test

import (
	"os"
	"testing"

	"github.com/charliemcelfresh/canonical-go/internal/testutil"
)

func TestMain(m *testing.M) {
	testutil.LoadTestEnv()
	os.Exit(m.Run())
}
