package ninep

import (
	"encoding/binary"
	"io"
	"log"
	"net"
	"sync"
)

// Srv handles the marshalling and session management
// for a FS. Setting Chatty9P to true will cause message
// string representations to be printed to stderr.
type Srv struct {
	msize int

	ch chan message
	rf respFunc

	//fid->Qid management
	fm  map[uint32]*Qid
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

// NewSrv allocates a new Srv struct. For each new session
// a new FS is substantiated through the fsf function,
// this allows the FS to store session specific
// state like attached usernames.
func NewSrv(fsf FSMaker) *Srv {
	s := &Srv{
		ch: make(chan message),

		fm:  make(map[uint32]*Qid),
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

// ServeIO start the Srv using the arguments
// as input and output for messages.
func (s *Srv) ServeIO(r io.Reader, w io.Writer) {
	go s.writeLoop(w)
	s.readLoop(r)
}

// Serve accepts new conenctions and spins off
// a goroutine for each new connection made.
func (s *Srv) Serve(l net.Listener) error {
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go s.ServeIO(c, c)
	}
}

// ListenAndServe is a helper function that wraps Serve
// that listens on the specific port before calling
// Serve.
func (s *Srv) ListenAndServe(port string) error {
	l, err := net.Listen("tcp", port)
	if err != nil {
		return err
	}
	return s.Serve(l)
}

func (s *Srv) newSession(fid uint32) FS {
	s.sessl.Lock()
	fs := s.fsf()
	s.sessions[fid] = fs
	s.sessl.Unlock()
	return fs
}

func (s *Srv) getSess(t message, fid uint32) (*Qid, FS) {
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
	return qid, fs
}

func (s *Srv) setQid(fid uint32, q *Qid) {
	s.fml.Lock()
	s.fm[fid] = q
	s.fml.Unlock()
}

const headersize = 4 + 1 + 2

func (s *Srv) writeLoop(to io.Writer) {
	for m := range s.ch {
		if s.Chatty9P {
			log.Println("<-", m)
		}
		var l uint32 = uint32(headersize + m.size())
		b := make([]byte, l)
		binary.LittleEndian.PutUint32(b, l)
		b[4] = m.typ()
		binary.LittleEndian.PutUint16(b[5:], m.tag())
		m.encode(b[7:])
		if _, err := to.Write(b); err != nil {
			log.Fatal("writeLoop:", err)
		}
	}
}

// Returns a callback function that can be used
// for T* messages, checks for flushed messages
// and caches fid <-> qid relations.
func (s *Srv) respFunc() respFunc {
	return func(t message, r message, err string) {
		if s.Chatty9P {
			log.Println("-> ", t)
		}
		s.flushl.Lock()
		if _, ok := s.flushed[t.tag()]; ok {
			//client has flushed our request
			//we take the time now to notify them that the
			//tag can be used again.
			//TODO: do this earlier and murder the request in flight
			delete(s.flushed, t.tag())
			s.ch <- &_Rflush{tg: t.tag()}
			s.flushl.Unlock()
			return
		}
		s.flushl.Unlock()
		if err != "" {
			s.ch <- &_Rerror{tg: t.tag(), Ename: err}
			return
		}
		switch v := r.(type) {
		case *_Rversion, *_Rflush, *_Rread, *_Rwrite, *_Rclunk, *_Rremove, *_Rstat, *_Rwstat:
		case *_Rattach:
			ta := t.(*Tattach)
			s.setQid(ta.fid, v.Qid)
		case *_Rauth:
			ta := t.(*Tauth)
			s.setQid(ta.afid, v.Qid)
		case *_Rcreate:
			tc := t.(*Tcreate)
			s.setQid(tc.fid, v.Qid)
		case *_Ropen:
			tp := t.(*Topen)
			s.setQid(tp.fid, v.Qid)
		case *_Rwalk:
			s.rwalk(t.(*_Twalk), v)
			return
		default:
			panic("missing case")
		}
		s.ch <- r
	}
}

func (s *Srv) readLoop(from io.Reader) {
	var sb [headersize]byte
	defer close(s.ch)
	for {
		if _, err := io.ReadFull(from, sb[:]); err != nil {
			if err != io.EOF {
				log.Println("readLoop: short read: ", err)
			}
			return
		}
		size := binary.LittleEndian.Uint32(sb[:])
		typ := sb[4]
		tag := binary.LittleEndian.Uint16(sb[5:])
		b := make([]byte, size-headersize)
		if _, err := io.ReadFull(from, b); err != nil {
			if err != io.EOF {
				log.Println("readLoop: short read: ", err)
			}
			return
		}
		switch typ {
		case tversion:
			t := &_Tversion{rf: s.rf, tg: tag}
			t.decode(b)
			s.version(t)
		case tauth:
			t := &Tauth{rf: s.rf, tg: tag}
			t.decode(b)
			t.StrErr("authentication not required")
		case tattach:
			t := &Tattach{rf: s.rf, tg: tag}
			t.decode(b)
			fs := s.newSession(t.fid)
			fs.Attach(t)
		case twalk:
			t := &_Twalk{rf: s.rf, tg: tag}
			t.decode(b)
			s.twalk(t)
		case tcreate:
			t := &Tcreate{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Create(t, q)
			}
		case topen:
			t := &Topen{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Open(t, q)
			}
		case twrite:
			t := &Twrite{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Write(t, q)
			}
		case tread:
			t := &Tread{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Read(t, q)
			}
		case tstat:
			t := &Tstat{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Stat(t, q)
			}
		case twstat:
			t := &Twstat{rf: s.rf, tg: tag, Dir: &Dir{}}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Wstat(t, q)
			}
		case tremove:
			t := &Tremove{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Remove(t, q)
			}
		case tclunk:
			t := &Tclunk{rf: s.rf, tg: tag}
			t.decode(b)
			if q, fs := s.getSess(t, t.fid); q != nil {
				fs.Clunk(t, q)
			}
		case tflush:
			t := &_Tflush{rf: s.rf, tg: tag}
			t.decode(b)
			s.flushl.Lock()
			s.flushed[t.tg] = struct{}{}
			s.flushl.Unlock()
			t.Respond()
		}
	}
}

const notag = 65535
const Ninep2000 = "9P2000"

func (s *Srv) version(t *_Tversion) {
	if t.Version != Ninep2000 {
		t.StrErr("version != 9P2000")
		return
	}
	if t.tg != notag {
		t.StrErr("version: protocol botch: tag != NOTAG")
		return
	}
	s.msize = int(t.Msize)
	t.Respond(t.Msize, t.Version)
}

func (s *Srv) twalk(t *_Twalk) {
	s.fml.RLock()
	start, ok := s.fm[t.fid]
	s.fml.RUnlock()
	if !ok {
		t.StrErr("start fid invalid")
		return
	}
	s.sessl.RLock()
	fs, ok := s.sessions[t.fid]
	s.sessl.RUnlock()
	if !ok {
		t.StrErr("start fid invalid")
		return
	}
	cur := start
	var out []Qid
	for i := range t.Names {
		n := fs.Walk(cur, t.Names[i])
		if n == nil {
			break
		}
		out = append(out, *n)
		cur = n
	}
	t.Respond(out)
}

func (s *Srv) rwalk(t *_Twalk, r *_Rwalk) {
	s.sessl.Lock()
	os, ok := s.sessions[t.fid]
	if !ok {
		s.sessl.Unlock()
		s.ch <- &_Rerror{tg: t.tg, Ename: "walk: oldfid does not exist"}
		return
	}
	s.sessions[t.newfid] = os
	s.sessl.Unlock()
	s.fml.Lock()
	if len(t.Names) == 0 {
		oq, ok := s.fm[t.fid]
		if !ok {
			s.fml.Unlock()
			s.ch <- &_Rerror{tg: t.tg, Ename: "walk: oldfid does not exist"}
			return
		}
		s.fm[t.newfid] = oq
	} else if len(r.Qid) == 0 {
		s.fml.Unlock()
		s.ch <- &_Rerror{tg: t.tg, Ename: "directory entry not found"}
		return
	} else {
		newq := r.Qid[len(r.Qid)-1]
		s.fm[t.newfid] = &newq
	}
	s.fml.Unlock()
	s.ch <- r
}
