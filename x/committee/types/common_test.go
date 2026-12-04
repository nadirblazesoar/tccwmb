// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package types_test

import (
	"os"
	"testing"

	"github.com/kava-labs/kava/app"
)

func TestMain(m *testing.M) {
	// Configure the prefix before any test populates the SDK address cache.
	app.SetSDKConfig()
	os.Exit(m.Run())
}
