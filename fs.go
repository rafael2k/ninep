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
	Create(t *Tcreate)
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
	msize int

	ch chan Message
	rf respFunc

	//fid management
	fm  map[uint32]Qid
	fml *sync.RWMutex

	//req management
	flushed map[uint16]struct{}
	flushl  *sync.Mutex

	Chatty9P bool
}

func NewSrv(fs FS) *Srv {
	s := &Srv{fs: fs}
	s.ch = make(chan Message)
	s.rf = s.respFunc()
	s.fml = &sync.RWMutex{}
	s.flushl = &sync.Mutex{}
	s.fm = make(map[uint32]Qid)
	s.flushed = make(map[uint16]struct{})
	return s
}

const headerSize = 4 + 1 + 2
const NoTag = 65535

func (s *Srv) writeLoop(to io.Writer) {
	for m := range s.ch {
		if s.Chatty9P {
			log.Println("<-", m)
		}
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

//Returns a callback function that can be used
//for T* messages, checks for flushed messages
//and caches fid <-> qid relations.
func (s *Srv) respFunc() respFunc {
	return func(t Message, r Message, err string) {
		if s.Chatty9P {
			log.Println("-> ", t)
		}
		s.flushl.Lock()
		if _, ok := s.flushed[t.Tag()]; ok {
			//client has flushed our request
			//we take the time now to notify them that the
			//tag can be used again.
			//TODO: do this earlier and murder the request in flight
			delete(s.flushed, t.Tag())
			s.ch <- &Rflush{tag: t.Tag()}
			s.flushl.Unlock()
			return
		}
		s.flushl.Unlock()
		if err != "" {
			s.ch <- &Rerror{tag: t.Tag(), Err: err}
			return
		}
		switch v := r.(type) {
		case *Rversion, *Rflush, *Rread, *Rwrite, *Rclunk, *Rremove, *Rstat, *Rwstat:
		case *Rattach:
			ta := t.(*Tattach)
			s.fml.Lock()
			s.fm[ta.Fid] = v.Qid
			s.fml.Unlock()
		case *Rauth:
			ta := t.(*Tauth)
			s.fml.Lock()
			s.fm[ta.Afid] = v.Qid
			s.fml.Unlock()
		case *Rcreate:
			tc := t.(*Tcreate)
			s.fml.Lock()
			s.fm[tc.Fid] = v.Qid
			s.fml.Unlock()
		case *Ropen:
			tp := t.(*Topen)
			s.fml.Lock()
			s.fm[tp.Fid] = v.Qid
			s.fml.Unlock()
		case *Rwalk:
			tw := t.(*Twalk)
			s.fml.Lock()
			if len(tw.Names) == 0 {
				oq, ok := s.fm[tw.Fid]
				if !ok {
					s.fml.Unlock()
					s.ch <- &Rerror{tag: tw.tag, Err: "walk: oldfid does not exist"}
					return
				}
				s.fm[tw.NewFid] = oq
			} else {
				newq := v.Qids[len(v.Qids)-1]
				s.fm[tw.NewFid] = newq
			}
			s.fml.Unlock()
		default:
			panic("missing case")
		}
		s.ch <- r
	}
}

func (s *Srv) getQid(t Message, fid uint32) *Qid {
	s.fml.RLock()
	qid, ok := s.fm[fid]
	s.fml.RUnlock()
	if !ok {
		s.rf(t, nil, "invalid fid")
		return nil
	}
	return &qid
}

func (s *Srv) readLoop(from io.Reader) {
	var sb [headerSize]byte
	defer close(s.ch)
	for {
		if _, err := io.ReadFull(from, sb[:]); err != nil {
			log.Fatal("dispatchreq short read, connection state likely borked:", err)
		}
		size := binary.LittleEndian.Uint32(sb[:])
		typ := sb[4]
		log.Printf("incoming type: %d\n", typ)
		tag := binary.LittleEndian.Uint16(sb[5:])
		b := make([]byte, size-headerSize)
		if _, err := io.ReadFull(from, b); err != nil {
			log.Fatal("dispatchreq short read, connection state likely borked:", err)
		}
		switch typ {
		case tversion:
			t := &Tversion{rf: s.rf, Version: Version{tag: tag}}
			t.Decode(b)
			s.version(t)
		case tauth:
			t := &Tauth{rf: s.rf, tag: tag}
			t.Decode(b)
			t.Respond(nil, "authentication not required")
		case tattach:
			t := &Tattach{rf: s.rf, tag: tag}
			t.Decode(b)
			s.fs.Attach(t)
		case twalk:
			t := &Twalk{rf: s.rf, tag: tag}
			t.Decode(b)
			s.walk(t)
		case tcreate:
			t := &Tcreate{rf: s.rf, tag: tag}
			t.Decode(b)
			s.fs.Create(t)
		case topen:
			t := &Topen{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Open(t, q)
			}
		case twrite:
			t := &Twrite{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Write(t, q)
			}
		case tread:
			t := &Tread{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Read(t, q)
			}
		case tstat:
			t := &Tstat{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Stat(t, q)
			}
		case twstat:
			t := &Twstat{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Wstat(t, q)
			}
		case tremove:
			t := &Tremove{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Remove(t, q)
			}
		case tclunk:
			t := &Tclunk{rf: s.rf, tag: tag}
			t.Decode(b)
			if q := s.getQid(t, t.Fid); q != nil {
				s.fs.Clunk(t, q)
			}
		case tflush:
			t := &Tclunk{rf: s.rf, tag: tag}
			t.Decode(b)
			s.flushl.Lock()
			s.flushed[t.tag] = struct{}{}
			s.flushl.Unlock()
		}
	}
}

func (s *Srv) loop(rw io.ReadWriter) {
	go s.writeLoop(rw)
	go s.readLoop(rw)
}

func (s *Srv) version(t *Tversion) {
	if t.Version.Version != Ninep2000 {
		t.Respond(nil, "version != 9P2000")
		return
	}
	if t.tag != NoTag {
		t.Respond(nil, "version: protocol botch: tag != NOTAG")
		return
	}
	s.msize = int(t.Version.IOUnit)
	t.Respond(&Rversion{Version: t.Version}, "")
}

func (s *Srv) walk(t *Twalk) {
	s.fml.RLock()
	start, ok := s.fm[t.Fid]
	s.fml.RUnlock()
	if !ok {
		t.Respond(nil, "start fid invalid")
		return
	}
	cur := &start
	var out []Qid
	for i := range t.Names {
		n := s.fs.Walk(cur, t.Names[i])
		if n == nil {
			break
		}
		out = append(out, *n)
		cur = n
	}
	t.Respond(&Rwalk{Qids: out}, "")
}
