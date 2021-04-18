package ninep

import (
	"encoding/binary"
	"fmt"
	"io"
)

const (
	//byte codes for each 9p message type
	tversion = iota + 100
	rversion
	tauth
	rauth
	tattach
	rattach
	terror /* illegal */
	rerror
	tflush
	rflush
	twalk
	rwalk
	topen
	ropen
	tcreate
	rcreate
	tread
	rread
	twrite
	rwrite
	tclunk
	rclunk
	tremove
	rremove
	tstat
	rstat
	twstat
	rwstat
)

type Message interface {
	Size() int
	Type() byte
	Encode(dst []byte) error
	Decode(src []byte) error
}

const headerSize = 4 + 1 + 2

func ReadMsg(r io.Reader) (Message, error) {
	var sb [headerSize]byte
	if n, err := r.Read(sb[:]); err != nil || n != len(sb) {
		return nil, fmt.Errorf("short read: %v", err)
	}
	size := binary.LittleEndian.Uint32(sb[:])
	t := sb[4]
	h := Header{0, nil}
	h.Tag = binary.LittleEndian.Uint16(sb[5:])
	b := make([]byte, size-headerSize)
	if n, err := r.Read(b); err != nil || n != len(b) {
		return nil, fmt.Errorf("short read: %v", err)
	}
	var m Message
	switch t {
	case tversion:
		m = &Tversion{Header: h}
	case rversion:
		m = &Rversion{Header: h}
	case tauth:
		m = &Tauth{Header: h}
	case rauth:
		m = &Rauth{Header: h}
	case rerror:
		m = &Rerror{Header: h}
	case tattach:
		m = &Tattach{Header: h}
	case rattach:
		m = &Rattach{Header: h}
	case twalk:
		m = &Twalk{Header: h}
	case rwalk:
		m = &Rwalk{Header: h}
	case topen:
		m = &Topen{Header: h}
	case ropen:
		m = &Ropen{Header: h}
	case twrite:
		m = &Twrite{Header: h}
	case rwrite:
		m = &Rwrite{Header: h}
	case tread:
		m = &Tread{Header: h}
	case rread:
		m = &Rread{Header: h}
	case tstat:
		m = &Tstat{Header: h}
	case rstat:
		m = &Rstat{Header: h}
	case twstat:
		m = &Twstat{Header: h}
	case rwstat:
		m = &Rwstat{Header: h}
	case tremove:
		m = &Tremove{Header: h}
	case rremove:
		m = &Rremove{Header: h}
	case tclunk:
		m = &Tclunk{Header: h}
	case rclunk:
		m = &Rclunk{Header: h}
	case tflush:
		m = &Tflush{Header: h}
	case rflush:
		m = &Rflush{Header: h}
	}
	return m, m.Decode(b)
}

type Header struct {
	Tag uint16

	c *Conn
}

func (h *Header) respond(m Message) error {
	var l uint32 = uint32(headerSize + m.Size())
	b := make([]byte, l)
	binary.LittleEndian.PutUint32(b, l)
	b[4] = m.Type()
	binary.LittleEndian.PutUint16(b[5:], h.Tag)
	err := m.Encode(b[7:])
	if err != nil {
		return err
	}
	return h.c.Send(h.Tag, b)
}

func (h *Header) Respond(m Message, err error) error {
	if err != nil {
		return h.respond(&Rerror{*h, err.Error()})
	}
	return h.respond(m)
}

func (h *Header) RespondString(m Message, str string) error {
	if str != "" {
		return h.respond(&Rerror{*h, str})
	}
	return h.respond(m)
}
