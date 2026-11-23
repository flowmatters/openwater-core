package io

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unreadable_inputs.h5 (see test/files/make_unreadable_inputs.py) stores a
// dataset with h5py's lzf filter, which libhdf5 cannot decode, and the same
// values uncompressed under /readable.
func unreadableFile(t *testing.T) string {
	fn := filepath.Join(os.Getenv("OW_TEST_PATH"), "unreadable_inputs.h5")
	_, err := os.Stat(fn)
	require.NoError(t, err, "test file %s missing; set OW_TEST_PATH", fn)
	return fn
}

func TestLoadReturnsReadableData(t *testing.T) {
	ref := H5Ref[float64]{Filename: unreadableFile(t), Dataset: "/readable"}
	loaded, err := ref.Load()
	require.NoError(t, err)
	assert.Equal(t, 1.0, loaded.Get([]int{0, 0, 0}))
	assert.Equal(t, 20.0, loaded.Get([]int{1, 1, 4}))
}

func TestLoadFailsWhenDataCannotBeDecoded(t *testing.T) {
	ref := H5Ref[float64]{Filename: unreadableFile(t), Dataset: "/MODELS/Sum/inputs"}
	_, err := ref.Load()
	require.Error(t, err, "a dataset that cannot be decoded must not load as zeros")
	assert.Contains(t, err.Error(), "/MODELS/Sum/inputs")
	assert.Contains(t, err.Error(), "compression filter",
		"libhdf5 gives no reason, so point at the likely cause")
}

func TestLoadSliceFailsWhenDataCannotBeDecoded(t *testing.T) {
	ref := H5Ref[float64]{Filename: unreadableFile(t), Dataset: "/MODELS/Sum/inputs",
		Slice: [][]int{{0, 1, 1}, nil, nil}}
	_, err := ref.Load()
	assert.Error(t, err)
}
