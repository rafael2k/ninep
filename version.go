package ninep

import "encoding/binary"

//Ninep2020 is the latest version of 9p.
const Ninep2020 = "9P2020"

//Version coresponds to the Tversion and Rversion
//message types.
type Version struct {
	IOUnit  uint32
	Version string
}

func (v *Version) Size() int {
	return 4 + 2 + len(v.Version)
}

func (v *Version) Encode(b []byte) error {
	binary.LittleEndian.PutUint32(b, v.IOUnit)
	PutStr(b[4:], v.Version)
	return nil
}

func (v *Version) Decode(data []byte) error {
	v.IOUnit = binary.LittleEndian.Uint32(data)
	_, v.Version = GetStr(data[4:])
	return nil
}

type Tversion struct {
	Header
	Version
}
type Rversion struct {
	Header
	Version
}

func (t *Tversion) Type() byte { return tversion }
func (r *Rversion) Type() byte { return rversion }
