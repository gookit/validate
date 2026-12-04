package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestIsIPv4_IPv6_mappedAddress(t *testing.T) {
	// IPv4-mapped IPv6 addresses are IPv6 text, not IPv4
	for _, ip := range []string{"::ffff:1.2.3.4", "::ffff:0102:0304"} {
		assert.False(t, IsIPv4(ip), ip)
		assert.True(t, IsIPv6(ip), ip)
		assert.True(t, IsIP(ip), ip)
	}
	assert.False(t, IsCIDRv4("::ffff:1.2.3.4/120"))
	assert.True(t, IsCIDRv6("::ffff:1.2.3.4/120"))

	assert.True(t, IsIPv4("1.2.3.4"))
	assert.False(t, IsIPv6("1.2.3.4"))
	assert.True(t, IsIPv6("::1"))
	assert.True(t, IsCIDRv4("1.2.3.4/24"))
	assert.False(t, IsCIDRv6("1.2.3.4/24"))
}
