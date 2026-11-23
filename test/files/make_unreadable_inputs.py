'''
Write unreadable_inputs.h5: a two-node Sum model whose inputs use h5py's lzf
filter. lzf is defined by h5py, not by HDF5, so the C library (and ow-sim)
cannot decode it on any platform. The same values are also stored
uncompressed under /readable for comparison.

    python make_unreadable_inputs.py
'''
import numpy as np
import h5py

inputs = np.arange(2 * 2 * 5, dtype=np.float64).reshape(2, 2, 5) + 1.0

with h5py.File('unreadable_inputs.h5', 'w') as f:
    f.create_dataset('META/models', data=np.array([b'Sum']))
    g = f.create_group('MODELS/Sum')
    g.create_dataset('batches', data=np.array([2], dtype=np.uint32))
    g.create_dataset('parameters', data=np.zeros((0, 2)))
    g.create_dataset('inputs', data=inputs, compression='lzf')
    f.create_dataset('readable', data=inputs)
