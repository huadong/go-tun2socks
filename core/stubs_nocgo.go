//go:build !cgo

package core

func NewLWIPStack() LWIPStack {
	return nil
}

func RegisterOutputFn(fn func([]byte) (int, error)) {
	// No-op
}
