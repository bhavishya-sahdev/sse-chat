package chat

type Client struct {
	ID     uint
	Send   chan []byte
	Closed chan bool
}
