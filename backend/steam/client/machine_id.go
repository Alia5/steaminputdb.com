package client

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
)

// machine_id is a binary KeyValues MessageObject, as SteamKit2 HardwareUtils.GetMachineID writes it:
// None "MessageObject", String "BB3", String "FF2", String "3B3", End, End.
// SteamKit2 fills BB3, FF2 and 3B3 with lowercase hex SHA1 of machine GUID, MAC address and disk ID.
// A server has no stable hardware identity, so each is random; only the format matches.

const (
	keyValueTypeNone   byte = 0
	keyValueTypeString byte = 1
	keyValueTypeEnd    byte = 8
	cStringTerminator  byte = 0
)

func newMachineID() []byte {
	var messageObject bytes.Buffer
	messageObject.WriteByte(keyValueTypeNone)
	messageObject.WriteString("MessageObject")
	messageObject.WriteByte(cStringTerminator)
	writeKeyValueString(&messageObject, "BB3", newMachineHash())
	writeKeyValueString(&messageObject, "FF2", newMachineHash())
	writeKeyValueString(&messageObject, "3B3", newMachineHash())
	messageObject.WriteByte(keyValueTypeEnd)
	messageObject.WriteByte(keyValueTypeEnd)
	return messageObject.Bytes()
}

func writeKeyValueString(messageObject *bytes.Buffer, key string, value string) {
	messageObject.WriteByte(keyValueTypeString)
	messageObject.WriteString(key)
	messageObject.WriteByte(cStringTerminator)
	messageObject.WriteString(value)
	messageObject.WriteByte(cStringTerminator)
}

func newMachineHash() string {
	hash := make([]byte, sha1.Size)
	_, _ = rand.Read(hash) // crypto/rand.Read never returns an error (go doc)
	return hex.EncodeToString(hash)
}
