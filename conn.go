package ninep

import (
	"errors"
	"io"
)

type Conn struct {
	io.Writer
}

func (c *Conn) Send(Tag uint16, b []byte) error {
	n, err := c.Write(b)
	if err != nil {
		return err
	}
	if n != len(b) {
		return errors.New("send: short write")
	}
	return nil
}
