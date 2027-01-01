package pkg

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRendererCacheRespectsRequestedWidth(t *testing.T) {
	narrow := getRenderer(40)
	wide := getRenderer(80)
	require.NotSame(t, narrow, wide)
	require.Same(t, narrow, getRenderer(40))
}

func TestNormalizeProxyURL(t *testing.T) {
	u, direct := NormalizeProxyURL("")
	require.Empty(t, u)
	require.False(t, direct)

	u, direct = NormalizeProxyURL("127.0.0.1:7890")
	require.Equal(t, "http://127.0.0.1:7890", u)
	require.False(t, direct)

	u, direct = NormalizeProxyURL("socks5://127.0.0.1:1080")
	require.Equal(t, "socks5://127.0.0.1:1080", u)
	require.False(t, direct)

	u, direct = NormalizeProxyURL("direct")
	require.Empty(t, u)
	require.True(t, direct)
}
