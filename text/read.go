// Package text provides some utilities to work with text files.
package text

import (
	"bytes"
	"io"

	"github.com/rprtr258/fun"
	"github.com/rprtr258/fun/iter"

	"miren.dev/proof/constrain"
)

const defaultChunkSize = 4 * 1024 // 4 KB

// ReadByteChunks read using buffer of chunkSize size
func ReadByteChunks(r io.Reader, chunkSize int) iter.Seq[fun.Result[[]byte]] {
	constrain.Needs()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(r fun.Result[[]byte]) bool) {
		b := make([]byte, chunkSize)
		for {
			n, err := r.Read(b)
			if !yield(fun.Result[[]byte]{append([]byte(nil), b[:n]...), err}) {
				return
			}
			if err == io.EOF {
				return
			}
		}
	}
}

// SplitBySeparator splits byte-chunk stream by the given separator.
func SplitBySeparator(seq iter.Seq[[]byte], sep byte) iter.Seq[[]byte] {
	constrain.Needs()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func([]byte) bool) {
		var curBuf []byte
		seq(func(chunk []byte) bool {
			curBuf = append(curBuf, chunk...)
			for {
				idx := bytes.IndexByte(curBuf, sep)
				if idx == -1 {
					return false
				}

				if !yield(curBuf[:idx]) {
					return true
				}
				curBuf = curBuf[idx+1:]
			}
		})

		yield(curBuf)
	}
}

// ReadLines reads text file line-by-line.
func ReadLines(reader io.Reader) iter.Seq[string] {
	constrain.Needs()
	constrain.NoOverflow()

	chunks := ReadByteChunks(reader, defaultChunkSize)

	pull, stop := chunks.Pull()
	defer stop()

	return SplitBySeparator(func(yield func([]byte) bool) {
		for r, ok := pull(); ok; r, ok = pull() {
			if r.Err != nil || !yield(r.Value) {
				return
			}
		}
	}, '\n').
		Map(func(x []byte) string { return string(x) })
}
