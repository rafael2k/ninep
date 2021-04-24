package ninep

//go:generate go run genproto.go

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

type message interface {
	size() int
	typ() byte
	tag() uint16
	encode(dst []byte)
	decode(src []byte)
}

type respFunc func(t message, r message, err string)
