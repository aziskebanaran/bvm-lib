package utils

import (
	"testing"
	"github.com/aziskebanaran/bvm-lib/constants"
	"github.com/stretchr/testify/assert"
)

func TestBuildKey(t *testing.T) {
	// Test BuildKey standar
	key := BuildKey(constants.PrefixIdentity, "@azis")
	assert.Equal(t, "id:@azis", key)

	// Test Proteksi Double Prefix
	doubleKey := BuildKey(constants.PrefixIdentity, "id:@azis")
	assert.Equal(t, "id:@azis", doubleKey, "Harus mencegah double prefix")

	// Test SubKey (Inventory)
	subKey := BuildSubKey(constants.PrefixInv, "bvmf123", "ITEM99")
	assert.Equal(t, "inv:bvmf123:ITEM99", subKey)
}
