package mqtt

import (
	"net"
	"testing"
	"time"

	"github.com/evcc-io/evcc/util"
	"github.com/stretchr/testify/require"
)

// the connection manager retries forever, the client must fail on the first error instead
func TestConnectError(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())

	start := time.Now()
	_, err = NewClient(util.NewLogger("foo"), addr, "", "", ClientID(), 1, false, "", "", "")
	require.Error(t, err)
	require.Less(t, time.Since(start), 5*time.Second)
}

func TestConnectReportsLegacyBroker(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	responded := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			responded <- err
			return
		}
		defer conn.Close()
		if _, err := conn.Read(make([]byte, 1024)); err != nil {
			responded <- err
			return
		}
		_, err = conn.Write([]byte{0x20, 2, 0, 1})
		responded <- err
	}()

	_, err = NewClient(util.NewLogger("mqtt"), listener.Addr().String(), "", "", ClientID(), 1, false, "", "", "")
	require.ErrorContains(t, err, "may not support MQTT 5")
	require.NoError(t, <-responded)
}
