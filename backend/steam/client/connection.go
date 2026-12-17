package client

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"golang.org/x/net/websocket"
	"google.golang.org/protobuf/proto"
)

const (
	protoMask  uint32 = 0x80000000
	eMsgMask   uint32 = 0x7FFFFFFF
	msgHdrSize        = 20
	jobIDNone  uint64 = ^uint64(0)
)

var (
	errPacketTooShort = errors.New("packet too short")
	errHeaderExceeds  = errors.New("proto header exceeds packet")
)

type packet struct {
	eMsg   EMsg
	header *CMsgProtoBufHeader
	body   []byte
}

func parsePacket(data []byte) (*packet, error) {
	if len(data) < 4 {
		return nil, errPacketTooShort
	}
	raw := binary.LittleEndian.Uint32(data[:4])
	eMsg := EMsg(raw & eMsgMask)
	if raw&protoMask == 0 {
		if len(data) < msgHdrSize {
			return nil, errPacketTooShort
		}
		return &packet{eMsg: eMsg, body: data[msgHdrSize:]}, nil
	}
	if len(data) < 8 {
		return nil, errPacketTooShort
	}
	hLen := binary.LittleEndian.Uint32(data[4:8])
	if len(data) < int(8+hLen) {
		return nil, errHeaderExceeds
	}
	hdr := &CMsgProtoBufHeader{}
	if err := proto.Unmarshal(data[8:8+hLen], hdr); err != nil {
		return nil, fmt.Errorf("%w: %w", errHeaderExceeds, err)
	}
	return &packet{eMsg: eMsg, header: hdr, body: data[8+hLen:]}, nil
}

// Steam stopped completing logons on TCP CMs on 2026-12-15 (ClientLogon answers EResult ServiceUnavailable),
// GetCMListForConnect lists only "websockets" CMs. WebSocket CMs run over TLS, one message per binary frame,
// without the TCP channel encryption handshake (SteamKit2 WebSocketConnection).
type connection struct {
	conn      *websocket.Conn
	sessionID int32
	steamID   uint64
}

func dial(cmURL string, timeout time.Duration) (*connection, error) {
	location, err := url.Parse(cmURL)
	if err != nil {
		return nil, err
	}
	// CMs refuse the handshake with 403 for a wss:// Origin and accept an https:// one.
	config, err := websocket.NewConfig(cmURL, "https://"+location.Hostname())
	if err != nil {
		return nil, err
	}
	config.Dialer = &net.Dialer{
		Timeout: timeout,
	}
	conn, err := websocket.DialConfig(config)
	if err != nil {
		return nil, err
	}
	return &connection{conn: conn}, nil
}

func (c *connection) read() ([]byte, error) {
	var payload []byte
	err := websocket.Message.Receive(c.conn, &payload)
	return payload, err
}

func (c *connection) writeProtoMsg(eMsg EMsg, body proto.Message, jobID ...uint64) error {
	hdr := &CMsgProtoBufHeader{}
	if len(jobID) > 0 {
		hdr.JobidSource = &jobID[0]
	}
	if c.sessionID != 0 {
		hdr.ClientSessionid = new(c.sessionID)
	}
	if c.steamID != 0 {
		hdr.Steamid = new(c.steamID)
	}
	var bodyBytes []byte
	if body != nil {
		var err error
		if bodyBytes, err = proto.Marshal(body); err != nil {
			return err
		}
	}
	hdrBytes, err := proto.Marshal(hdr)
	if err != nil {
		return err
	}
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.LittleEndian, uint32(eMsg)|protoMask)
	_ = binary.Write(buf, binary.LittleEndian, uint32(len(hdrBytes)))
	buf.Write(hdrBytes)
	buf.Write(bodyBytes)
	return websocket.Message.Send(c.conn, buf.Bytes())
}

func (c *connection) close() error { return c.conn.Close() }
