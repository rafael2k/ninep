package ninep

import (
	"fmt"
	"net"
	"testing"
)

type testfs struct {
	i     int
	msg   []byte
	rootD Dir
	fileD Dir
}

func (e *testfs) Attach(t *Tattach) {
	e.msg = []byte(fmt.Sprintf("You are lucky number %d\n", e.i))
	e.fileD = Dir{
		Qid:  Qid{1, 0, 0},
		Mode: 0x4,
		Len:  uint64(len(e.msg)),
		Name: "test",
		Uid:  "moody",
		Gid:  "moody",
		Muid: "moody",
	}
	e.rootD = Dir{
		Qid:  Qid{0, 0, 0x80},
		Name: "/",
		Mode: 0x80000000 | 0777,
		Uid:  "moody",
		Gid:  "moody",
		Muid: "moody",
	}
	t.Respond(&Rattach{Qid: Qid{0, 0, 0x80}}, "")
}

func (e *testfs) Walk(cur *Qid, next string) *Qid {
	if cur.Path == 0 && next == "test" {
		return &Qid{1, 0, 0}
	}
	return nil
}

func (e *testfs) Open(t *Topen, q *Qid) {
	t.Respond(&Ropen{Qid: *q, IOUnit: 8192}, "")
}

func (e *testfs) Read(t *Tread, q *Qid) {
	switch q.Path {
	case 0:
		ReadDir(t, []Dir{e.fileD})
	case 1:
		ReadBuf(t, e.msg)
	default:
		t.Respond(nil, "no such file or directory")
	}
}

func (e *testfs) Stat(t *Tstat, q *Qid) {
	switch q.Path {
	case 0:
		t.Respond(&Rstat{Dir: e.rootD}, "")
	case 1:
		t.Respond(&Rstat{Dir: e.fileD}, "")
	default:
		t.Respond(nil, "no such file or directory")
	}
}

func (e *testfs) Write(t *Twrite, q *Qid)   { t.Respond(nil, "not implemented") }
func (e *testfs) Wstat(t *Twstat, q *Qid)   { t.Respond(nil, "not implemented") }
func (e *testfs) Remove(t *Tremove, q *Qid) { t.Respond(nil, "not implemented") }
func (e *testfs) Clunk(t *Tclunk, q *Qid)   { t.Respond(nil, "not implemented") }
func (e *testfs) Create(t *Tcreate, q *Qid) { t.Respond(nil, "not implemented") }

//works but needs to be made automatic
func TestSrv(t *testing.T) {
	i := 0
	srv := NewSrv(func() FS { i++; return &testfs{i: i} })
	srv.Chatty9P = true
	l, err := net.Listen("tcp", ":9999")
	if err != nil {
		t.Fatal(err)
	}
	c, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	go srv.writeLoop(c)
	srv.readLoop(c)
}
