package ninep

import (
	"encoding/binary"
	"io"
	"log"
	"sync"
)

type FS interface {
	Attach(t *Tattach)
	Walk(cur *Qid, next string) *Qid
	Open(t *Topen, q *Qid)
	Write(t *Twrite, q *Qid)
	Read(t *Tread, q *Qid)
	Stat(t *Tstat, q *Qid)
	Wstat(t *Twstat, q *Qid)
	Remove(t *Tremove, q *Qid)
	Clunk(t *Tclunk, q *Qid)
}

type Srv struct {
	fs    FS
	reqs  map[uint16]bool
	msize int
}

const headerSize = 4 + 1 + 2
const NoTag = 65535

func (s *Srv) writeLoop(to io.Writer, from chan Message) {
	for m := range from {
		var l uint32 = uint32(headerSize + m.Size())
		b := make([]byte, l)
		binary.LittleEndian.PutUint32(b, l)
		b[4] = m.Type()
		binary.LittleEndian.PutUint16(b[5:], m.Tag())
		err := m.Encode(b[7:])
		if err != nil {
			log.Println("writeLoop:", err)
			continue
		}
		if _, err = to.Write(b); err != nil {
			log.Fatal("writeLoop:", err)
		}
	}
}

func (s *Srv) readLoop(from io.Reader, to chan Message) {
	defer close(to)
	var sb [headerSize]byte
	fm := make(map[uint32]Qid)
	fml := &sync.RWMutex{}
	rf := func(t Message, r Message, err string) {
		if err != "" {
			to <- &Rerror{tag: t.Tag(), Err: err}
			return
		}
		switch v := r.(type) {
		case *Rversion, *Rflush, *Rread, *Rwrite, *Rclunk, *Rremove, *Rstat, *Rwstat:
		case *Rattach:
			ta := t.(*Tattach)
			fml.Lock()
			fm[ta.Fid] = v.Qid
			fml.Unlock()
		case *Rauth:
			ta := t.(*Tauth)
			fml.Lock()
			fm[ta.Afid] = v.Qid
			fml.Unlock()
		case *Rcreate:
			tc := t.(*Tcreate)
			fml.Lock()
			fm[tc.Fid] = v.Qid
			fml.Unlock()
		case *Ropen:
			tp := t.(*Topen)
			fml.Lock()
			fm[tp.Fid] = v.Qid
			fml.Unlock()
		case *Rwalk:
			tw := t.(*Twalk)
			fml.Lock()
			if len(tw.Names) == 0 {
				oq, ok := fm[tw.Fid]
				if !ok {
					to <- &Rerror{tag: tw.tag, Err: "walk: oldfid does not exist"}
					return
				}
				fm[tw.NewFid] = oq
			} else {
				newq := v.Qids[len(v.Qids)-1]
				fm[tw.NewFid] = newq
			}

			fml.Unlock()
		default:
			panic("missing case")
		}
		to <- r
	}
	for {
		if _, err := io.ReadFull(from, sb[:]); err != nil {
			log.Fatal("dispatchreq short read, connection state likely borked:", err)
		}
		size := binary.LittleEndian.Uint32(sb[:])
		typ := sb[4]
		tag := binary.LittleEndian.Uint16(sb[5:])
		b := make([]byte, size-headerSize)
		if _, err := io.ReadFull(from, b); err != nil {
			log.Fatal("dispatchreq short read, connection state likely borked:", err)
		}
		switch typ {
		case tversion:
			t := &Tversion{rf: rf, Version: Version{tag: tag}}
			t.Decode(b)
			s.version(t)
		case tauth:
		case tattach:
		case twalk:
		case topen:
		case twrite:
		case tread:
		case tstat:
		case twstat:
		case tremove:
		case tclunk:
		case tflush:
		}
	}
}

func (s *Srv) loop(rw io.ReadWriter) {
	ch := make(chan Message)
	go s.writeLoop(rw, ch)
	go s.readLoop(rw, ch)
}

func (s *Srv) version(t *Tversion) {
	if t.Version.Version != Ninep2020 {
		t.Respond(nil, "version != 9P2020")
		return
	}
	if t.tag != NoTag {
		t.Respond(nil, "version: protocol botch: tag != NOTAG")
		return
	}
	s.msize = int(t.Version.IOUnit)
	t.Respond(&Rversion{Version: t.Version}, "")
}
