package unixsocket

import (
	"path/filepath"
	"testing"

	"github.com/remotehand/cnc"
	"github.com/remotehand/cnc/serdes/cbor"
)

func TestRoundTrip(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "cnc.sock")

	ln, err := Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	// Accept in background.
	type result struct {
		conn *Conn
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		c, err := ln.Accept()
		ch <- result{c, err}
	}()

	// Dial.
	client, err := Dial(sock)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	r := <-ch
	if r.err != nil {
		t.Fatal(r.err)
	}
	server := r.conn
	defer server.Close()

	// Send a RegisterRequest from client → server.
	req := cnc.RegisterRequest{
		Capability: cnc.CapabilityReport{
			ProtocolVersion: cnc.ProtocolV1,
			Hostname:        "test-host",
			Capabilities: []cnc.SessionTemplate{
				{Name: cnc.SessionTemplateShell},
			},
		},
	}

	if err := client.Send(MsgRegisterRequest, req); err != nil {
		t.Fatal(err)
	}

	env, err := server.Receive()
	if err != nil {
		t.Fatal(err)
	}
	if env.Type != MsgRegisterRequest {
		t.Fatalf("got type %d, want %d", env.Type, MsgRegisterRequest)
	}

	var got cnc.RegisterRequest
	if err := DecodePayload(env, &got); err != nil {
		t.Fatal(err)
	}
	if got.Capability.Hostname != "test-host" {
		t.Fatalf("hostname = %q, want %q", got.Capability.Hostname, "test-host")
	}
	if got.Capability.ProtocolVersion != cnc.ProtocolV1 {
		t.Fatalf("protocol = %q, want %q", got.Capability.ProtocolVersion, cnc.ProtocolV1)
	}

	// Send a RegisterResponse back.
	resp := cnc.RegisterResponse{
		AgentID: "agent-001",
		Config:  cnc.AgentConfig{HeartbeatInterval: 30},
	}
	if err := server.Send(MsgRegisterResponse, resp); err != nil {
		t.Fatal(err)
	}

	env, err = client.Receive()
	if err != nil {
		t.Fatal(err)
	}
	if env.Type != MsgRegisterResponse {
		t.Fatalf("got type %d, want %d", env.Type, MsgRegisterResponse)
	}

	var gotResp cnc.RegisterResponse
	if err := DecodePayload(env, &gotResp); err != nil {
		t.Fatal(err)
	}
	if gotResp.AgentID != "agent-001" {
		t.Fatalf("agent_id = %q, want %q", gotResp.AgentID, "agent-001")
	}
}

func TestChannelData(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "cnc.sock")

	ln, err := Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ch := make(chan *Conn, 1)
	go func() {
		c, _ := ln.Accept()
		ch <- c
	}()

	client, err := Dial(sock)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	server := <-ch
	defer server.Close()

	data := ChannelData{
		ChannelID: "ch-123",
		Data:      []byte("hello from channel"),
	}
	if err := client.Send(MsgChannelData, data); err != nil {
		t.Fatal(err)
	}

	env, err := server.Receive()
	if err != nil {
		t.Fatal(err)
	}
	if env.Type != MsgChannelData {
		t.Fatalf("got type %d, want %d", env.Type, MsgChannelData)
	}

	var got ChannelData
	if err := DecodePayload(env, &got); err != nil {
		t.Fatal(err)
	}
	if got.ChannelID != "ch-123" {
		t.Fatalf("channel_id = %q, want %q", got.ChannelID, "ch-123")
	}
	if string(got.Data) != "hello from channel" {
		t.Fatalf("data = %q, want %q", got.Data, "hello from channel")
	}
}

func TestCodecImplementsInterface(t *testing.T) {
	var c cnc.Codec = cbor.Codec{}

	orig := cnc.RegisterRequest{
		AgentID: "test",
		Capability: cnc.CapabilityReport{
			ProtocolVersion: cnc.ProtocolV1,
			Hostname:        "h",
		},
	}
	b, err := c.Marshal(orig)
	if err != nil {
		t.Fatal(err)
	}
	var got cnc.RegisterRequest
	if err := c.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.AgentID != orig.AgentID {
		t.Fatalf("agent_id = %q, want %q", got.AgentID, orig.AgentID)
	}
}
