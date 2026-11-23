package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A model whose stored inputs cannot be read must fail, not run on zeros.
// unreadable_inputs.h5 (test/files/make_unreadable_inputs.py) stores Sum
// inputs with h5py's lzf filter, which libhdf5 cannot decode.
func TestGenerationFailsWhenInputsCannotBeRead(t *testing.T) {
	fn := filepath.Join(os.Getenv("OW_TEST_PATH"), "unreadable_inputs.h5")
	_, err := os.Stat(fn)
	require.NoError(t, err, "test file %s missing; set OW_TEST_PATH", fn)

	mr, err := initModel(fn, "Sum", fn)
	require.NoError(t, err)
	require.True(t, mr.hasInputs)

	_, err = mr.GetGeneration(0)
	require.Error(t, err, "inputs that cannot be decoded were replaced with zeros")
	assert.Contains(t, err.Error(), "/MODELS/Sum/inputs")
}
