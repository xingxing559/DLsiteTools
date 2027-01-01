package httpx

import "testing"

func TestExplicitProxyPort(t *testing.T) {
	for _, raw := range []string{"http://localhost:80", "https://[::1]:443", "socks5://localhost:65535"} {
		if err := ValidateProxyURL(raw); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
	for _, raw := range []string{"http://[::1]", "http://:80", "socks5://localhost:0", "http://localhost:65536", "https://localhost:"} {
		if ValidateProxyURL(raw) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
