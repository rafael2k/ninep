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
	Create(t *Tcreate, q *Qid)
	Open(t *Topen, q *Qid)
	Write(t *Twrite, q *Qid)
	Read(t *Tread, q *Qid)
	Stat(t *Tstat, q *Qid)
	Wstat(t *Twstat, q *Qid)
	Remove(t *Tremove, q *Qid)
	Clunk(t *Tclunk, q *Qid)
}

type FSMaker func() FS

type Srv struct {
	msize int

	ch chan Message
	rf respFunc

	//fid->Qid management
	fm  map[uint32]Qid
	fml *sync.RWMutex

	//req management
	flushed map[uint16]struct{}
	flushl  *sync.Mutex

	//session management
	fsf      FSMaker
	sessions map[uint32]FS
	sessl    *sync.RWMutex

	Chatty9P bool
}

func NewSrv(fsf FSMaker) *Srv {
	s := &Srv{
		ch: make(chan Message),

		fm:  make(map[uint32]Qid),
		fml: &sync.RWMutex{},

		flushed: make(map[uint16]struct{}),
		flushl:  &sync.Mutex{},

		fsf:      fsf,
		sessions: make(map[uint32]FS),
		sessl:    &sync.RWMutex{},
	}
	s.rf = s.respFunc()
	return s
}

func (s *Srv) newSession(fid uint32) FS {
	s.sessl.Lock()
	fs := s.fsf()
	s.sessions[fid] = fs
	s.sessl.Unlock()
	return fs
}

func (s *Srv) getSess(t Message, fid uint32) (*Qid, FS) {
	s.fml.RLock()
	qid, ok := s.fm[fid]
	s.fml.RUnlock()
	if !ok {
		s.rf(t, nil, "invalid fid")
		return nil, nil
	}
	s.sessl.RLock()
	fs, ok := s.sessions[fid]
	s.sessl.RUnlock()
	if !ok {
		//fool me twice, shame on me
		panic("inconsistant state between qid and sess mapping")
	}
	return &qid, fs
}

func (s *Srv) setQid(fid uint32, q Qid) {
	s.fml.Lock()
	s.fm[fid] = q
	s.fml.Unlock()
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
			s.setQid(ta.Fid, v.Qid)
		case *Rauth:
			ta := t.(*Tauth)
			s.setQid(ta.Afid, v.Qid)
		case *Rcreate:
			tc := t.(*Tcreate)
			s.setQid(tc.Fid, v.Qid)
		case *Ropen:
			tp := t.(*Topen)
			s.setQid(tp.Fid, v.Qid)
		case *Rwalk:
			s.rwalk(t.(*Twalk), v)
			return
		default:
			panic("missing case")
		}
		s.ch <- r
	}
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
			fs := s.newSession(t.Fid)
			fs.Attach(t)
		case twalk:
			t := &Twalk{rf: s.rf, tag: tag}
			t.Decode(b)
			s.twalk(t)
		case tcreate:
			t := &Tcreate{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Create(t, q)
			}
		case topen:
			t := &Topen{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Open(t, q)
			}
		case twrite:
			t := &Twrite{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Write(t, q)
			}
		case tread:
			t := &Tread{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Read(t, q)
			}
		case tstat:
			t := &Tstat{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Stat(t, q)
			}
		case twstat:
			t := &Twstat{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Wstat(t, q)
			}
		case tremove:
			t := &Tremove{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Remove(t, q)
			}
		case tclunk:
			t := &Tclunk{rf: s.rf, tag: tag}
			t.Decode(b)
			if q, fs := s.getSess(t, t.Fid); q != nil {
				fs.Clunk(t, q)
			}
		case tflush:
			t := &Tflush{rf: s.rf, tag: tag}
			t.Decode(b)
			s.flushl.Lock()
			s.flushed[t.tag] = struct{}{}
			s.flushl.Unlock()
			t.Respond(&Rflush{}, "")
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

func (s *Srv) twalk(t *Twalk) {
	s.fml.RLock()
	start, ok := s.fm[t.Fid]
	s.fml.RUnlock()
	if !ok {
		t.Respond(nil, "start fid invalid")
		return
	}
	s.sessl.RLock()
	fs, ok := s.sessions[t.Fid]
	s.sessl.RUnlock()
	if !ok {
		t.Respond(nil, "start fid invalid")
		return
	}
	cur := &start
	var out []Qid
	for i := range t.Names {
		n := fs.Walk(cur, t.Names[i])
		if n == nil {
			break
		}
		out = append(out, *n)
		cur = n
	}
	t.Respond(&Rwalk{Qids: out}, "")
}

func (s *Srv) rwalk(t *Twalk, r *Rwalk) {
	s.sessl.Lock()
	os, ok := s.sessions[t.Fid]
	if !ok {
		s.sessl.Unlock()
		s.ch <- &Rerror{tag: t.tag, Err: "walk: oldfid does not exist"}
		return
	}
	s.sessions[t.NewFid] = os
	s.sessl.Unlock()
	s.fml.Lock()
	if len(t.Names) == 0 {
		oq, ok := s.fm[t.Fid]
		if !ok {
			s.fml.Unlock()
			s.ch <- &Rerror{tag: t.tag, Err: "walk: oldfid does not exist"}
			return
		}
		s.fm[t.NewFid] = oq
	} else {
		newq := r.Qids[len(r.Qids)-1]
		s.fm[t.NewFid] = newq
	}
	s.fml.Unlock()
	s.ch <- r
}
