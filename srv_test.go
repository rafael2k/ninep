package ninep

import (
	"fmt"
)

type testfs struct {
	i int
}

func (e *testfs) Attach(t *Tattach) {
	t.Respond(&Rattach{Qid: Qid{0, 0, 0x80}}, "")
}

func (e *testfs) Walk(cur *Qid, next string) *Qid {
	if cur.Path == 0 && next == "test" {
		return &Qid{1, 0, 0}
	}
	return nil
}

func (e *testfs) Open(t *Topen, q *Qid) {
	if q.Path != 1 {
		t.Respond(nil, "files does not exist")
		return
	}
	t.Respond(&Ropen{Qid: *q, IOUnit: 8192}, "")
}

const message = "hello?\n"

func readbuf(t *Tread, b []byte) {
	count := int(t.Count)
	off := int(t.Off)
	if off >= len(b) {
		t.Respond(&Rread{Data: []byte{}}, "")
		return
	}
	if off+count > len(b) {
		count = len(b) - off
	}
	t.Respond(&Rread{Data: b[off : off+count]}, "")
}

func (e *testfs) Read(t *Tread, q *Qid) {
	if q.Path != 1 {
		t.Respond(nil, "file does not exist")
		return
	}
	readbuf(t, []byte(fmt.Sprintf("You are lucky number %d\n", e.i)))
}

func (e *testfs) Write(t *Twrite, q *Qid)   { t.Respond(nil, "not implemented") }
func (e *testfs) Stat(t *Tstat, q *Qid)     { t.Respond(nil, "not implemented") }
func (e *testfs) Wstat(t *Twstat, q *Qid)   { t.Respond(nil, "not implemented") }
func (e *testfs) Remove(t *Tremove, q *Qid) { t.Respond(nil, "not implemented") }
func (e *testfs) Clunk(t *Tclunk, q *Qid)   { t.Respond(nil, "not implemented") }
func (e *testfs) Create(t *Tcreate, q *Qid) { t.Respond(nil, "not implemented") }

/*
//works but needs to be made automatic
func TestSrv(t *testing.T) {
	i := 0
	srv := NewSrv(func() FS { i++; return &testfs{i} })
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
*/
