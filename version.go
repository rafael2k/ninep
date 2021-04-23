package ninep

import "encoding/binary"

//Ninep2000 is the latest version of 9p.
const Ninep2000 = "9P2000"

//Version coresponds to the Tversion and Rversion
//message types.
type Version struct {
	t       uint16
	IOUnit  uint32
	Version string
}

func (v *Version) tag() uint16 { return v.t }

func (v *Version) size() int {
	return 4 + 2 + len(v.Version)
}

func (v *Version) encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, v.IOUnit)
	putStr(b[4:], v.Version)
	return nil
}

func (v *Version) decode(data []byte) error {
	v.IOUnit = binary.LittleEndian.Uint32(data)
	_, v.Version = getStr(data[4:])
	return nil
}

type Tversion struct {
	rf respFunc
	Version
}

func (t *Tversion) typ() byte { return tversion }

func (t *Tversion) Respond(r *Rversion, err string) {
	if r != nil {
		r.t = t.t
	}
	t.rf(t, r, err)
}

type Rversion struct {
	Version
}

func (r *Rversion) typ() byte { return rversion }
