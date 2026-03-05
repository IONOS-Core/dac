package generic_ip

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLayerTypeInit(t *testing.T) {
	assert.EqualValues(t, 1000, LayerType)
	assert.Equal(t, "IPGeneric", LayerType.String())
}
