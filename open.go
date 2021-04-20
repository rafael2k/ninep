package ninep

import "encoding/binary"

type Topen struct {
	rf    respFunc
	tag   uint16
	Fid   uint32
	OMode byte
}

func (t *Topen) Size() int   { return 5 }
func (t *Topen) Type() byte  { return topen }
func (t *Topen) Tag() uint16 { return t.tag }

func (t *Topen) Respond(r *Ropen, err string) {
	if r != nil {
		r.tag = t.tag
	}
	t.rf(t, r, err)
}

func (t *Topen) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, t.Fid)
	b[4] = t.OMode
	return nil
}

func (t *Topen) Decode(data []byte) error {
	t.Fid = binary.LittleEndian.Uint32(data)
	t.OMode = data[4]
	return nil
}

type Ropen struct {
	tag uint16
	Qid
	IOUnit uint32
}

func (r *Ropen) Size() int   { return r.Qid.Size() + 4 }
func (r *Ropen) Type() byte  { return ropen }
func (r *Ropen) Tag() uint16 { return r.tag }

func (r *Ropen) Encode(b []byte) error {
	r.Qid.Encode(b)
	binary.LittleEndian.PutUint32(b[13:], r.IOUnit)
	return nil
}

func (r *Ropen) Decode(data []byte) error {
	r.Qid.Decode(data)
	r.IOUnit = binary.LittleEndian.Uint32(data[13:])
	return nil
}
