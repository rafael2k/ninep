package ninep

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
	encode(dst []byte) error
	decode(src []byte) error
}

type respFunc func(t message, r message, err string)
