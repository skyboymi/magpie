package fasttools

import (
	"io"
	"net"
	"os"
	"testing"

	"github.com/yetone/magpie/internal/testenv"
)

const checkHoldArg = "--fasttools-check-hold"

// The tests run in a home of their own, never the user's real files.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == checkHoldArg {
		conn, err := net.Dial("tcp", os.Args[2])
		if err != nil {
			os.Exit(1)
		}
		_, _ = io.Copy(io.Discard, conn)
		_ = conn.Close()
		os.Exit(0)
	}
	testenv.Main(m)
}
