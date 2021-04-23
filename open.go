package ninep

import "encoding/binary"

type Topen struct {
	rf    respFunc
	t     uint16
	Fid   uint32
	OMode byte
}

func (t *Topen) size() int   { return 5 }
func (t *Topen) typ() byte  { return topen }
func (t *Topen) tag() uint16 { return t.t }

func (t *Topen) Respond(r *Ropen, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

func (t *Topen) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	b[4] = t.OMode
	return nil
}

func (t *Topen) decode(data []byte) error {
	t.Fid = binary.LittleEndian.Uint32(data)
	t.OMode = data[4]
	return nil
}

type Ropen struct {
	t uint16
	Qid
	IOUnit uint32
}

func (r *Ropen) size() int   { return r.Qid.size() + 4 }
func (r *Ropen) typ() byte  { return ropen }
func (r *Ropen) tag() uint16 { return r.t }

func (r *Ropen) encode(b []byte) error {
	r.Qid.encode(b)
	binary.LittleEndian.PutUint32(b[13:], r.IOUnit)
	return nil
}

func (r *Ropen) decode(data []byte) error {
	r.Qid.decode(data)
	r.IOUnit = binary.LittleEndian.Uint32(data[13:])
	return nil
}
