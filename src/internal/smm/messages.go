package smm

import (
	"encoding/json"
	"errors"
	"time"
)

// SMM's message types
type MsgType string
const (
	HEY MsgType = "HEY"
	SUB MsgType = "SUB"
	SYS MsgType = "SYS"
	SNP MsgType = "SNP"
	FIN MsgType = "FIN"
	ERR MsgType = "ERR"
)


// General structure of an SMM Message
type Message struct {
	Type 	MsgType 		`json:"type"`
	Topic 	string 			`json:"topic,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Internal payload structures
type HEYPayload struct {
	Identifier string 	`json:"identifier"`
	Version	   uint32 	`json:"version"`
	Topics	   []string `json:"topics"`
}

type SNPPayload struct {
	Count	  uint64 			`json:"count"`
	Timestamp time.Time 		`json:"timestamp"`
	Data 	  json.RawMessage	`json:"data"`
}


//-==---
// Functions to generate messages
//-==---

// Creates an unserialized HEY message
func NewHey(version uint32, identifier string, topics []string) (Message, error) {
	if len(topics) == 0 {
		return Message{}, errors.New("Empty topic list")
	}

	// Creating payload data
	msgData := HEYPayload{
		Identifier: identifier,
		Version: version,
		Topics: topics,
	}

	// Serializing payload and metadata
	payload, err := json.Marshal(msgData)
	if err != nil {
		return Message{}, err
	}

	hey := Message{
		Type: HEY,
		Payload: json.RawMessage(payload),
	}
	return hey, nil
}

// Creates an unserialized SUB message. The topic's existance must be verified by the application.
func NewSub(topic string) (Message, error) {
	payload, err := json.Marshal(topic)
	if err != nil {
		return Message{}, err
	}

	sub := Message{
		Type: SUB,
		Payload: json.RawMessage(payload),
	}
	return sub, nil
}

// Creates an unserialized SYS message
// Notice that sysMetadata is expected as an struct with JSON tags.
func NewSys(topic string, sysMetadata any) (Message, error) {
	payload, err := json.Marshal(sysMetadata)
	if err != nil {
		return Message{}, err
	}

	sys := Message{
		Type: SYS,
		Topic: topic,
		Payload: json.RawMessage(payload),
	}
	return sys, nil
}

// Creates a new SNP message, with applictation data
func NewSNP(topic string, count uint64, timestamp time.Time, data any) (Message, error) {
	serializedData, err := json.Marshal(data)
	if err != nil {
		return Message{}, err
	}

	// Creating the message's payload
	snpPayload := SNPPayload{
		Count: count,
		Timestamp: timestamp,
		Data: json.RawMessage(serializedData),
	}

	payload, err := json.Marshal(snpPayload)
	if err != nil {
		return Message{}, err
	}

	snp := Message{
		Type: SNP,
		Topic: topic,
		Payload: json.RawMessage(payload),
	}
	return snp, nil
}


// Creates an unserialized FIN package.
func NewFin(topic string) Message {
	fin := Message{
		Type: FIN,
		Topic: topic,
	}
	return fin
}

// Creates an unserialized ERR package.
func NewErr(topic string, errMsg string) (Message, error) {
	payload, err := json.Marshal(errMsg)
	if err != nil {
		return Message{}, err
	}

	sub := Message{
		Type: ERR,
		Topic: topic,
		Payload: json.RawMessage(payload),
	}
	return sub, nil
}
