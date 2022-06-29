package codecx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMD5(t *testing.T) {
	// md5 -s "horizon.ai"
	// MD5 ("horizon.ai") = b06db623ab792d290abde1397af5486d
	assert.Equal(t, MD5("horizon.ai"), "b06db623ab792d290abde1397af5486d")
}

func TestB64Decode(t *testing.T) {
	result, err := B64Decode("aG9yaXpvbi5haQ==")
	assert.Nil(t, err)
	assert.Equal(t, result, "horizon.ai")
}
