package coordinate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	c := Coordinate{0, 0}
	assert.True(t, c.IsZero())

	c = New(1.0, 2.0)
	assert.True(t, !c.IsZero())

	c = NewFromFloat32(1.0, 2.0)
	assert.True(t, !c.IsZero())

	c, err := NewFromString("1.0", "2.0")
	assert.Nil(t, err)
	assert.True(t, !c.IsZero())

	c, err = NewFromString("+1.0", "-2.0")
	assert.Nil(t, err)
	assert.True(t, !c.IsZero())

	_, err = NewFromString("bad", "num")
	assert.NotNil(t, err)
}
