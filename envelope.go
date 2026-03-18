package unixsocket

// MessageType tags the payload inside an Envelope so the receiver knows
// which CNC struct to decode into.
type MessageType uint8

const (
	MsgRegisterRequest  MessageType = 1
	MsgRegisterResponse MessageType = 2
	MsgSessionRequest   MessageType = 3
	MsgSession          MessageType = 4
	MsgCommand          MessageType = 5
	MsgCommandStatus    MessageType = 6
	MsgChannelUpdate    MessageType = 7
	MsgChannelData      MessageType = 8
	MsgHeartbeat        MessageType = 9
	MsgHeartbeatAck     MessageType = 10
)

// Envelope is the wire frame carried over the Unix socket.
// The outer length prefix is handled by Conn; Envelope is the CBOR body.
type Envelope struct {
	Type    MessageType `cbor:"1,keyasint"`
	Payload []byte      `cbor:"2,keyasint"`
}

// ChannelData carries raw bytes for an open channel.
type ChannelData struct {
	ChannelID string `cbor:"1,keyasint"`
	Data      []byte `cbor:"2,keyasint"`
}
