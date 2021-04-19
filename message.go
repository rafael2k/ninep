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

type Message interface {
	Size() int
	Type() byte
	Tag() uint16
	Encode(dst []byte) error
	Decode(src []byte) error
}

type respFunc func(t Message, r Message, err string)
