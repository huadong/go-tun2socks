package core

type LWIPStack interface {
	Write([]byte) (int, error)
	Close() error
	RestartTimeouts()
}
