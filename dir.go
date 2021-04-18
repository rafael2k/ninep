package ninep

import "encoding/binary"

type Qid struct {
	Path uint64
	Vers uint32
	Type byte
}

func (q *Qid) Size() int { return 8 + 4 + 1 }

func (q *Qid) Encode(b []byte) error {
	b[0] = q.Type
	binary.LittleEndian.PutUint32(b[1:], q.Vers)
	binary.LittleEndian.PutUint64(b[5:], q.Path)
	return nil
}

func (q *Qid) Decode(data []byte) error {
	q.Type = data[0]
	q.Vers = binary.LittleEndian.Uint32(data[1:])
	q.Path = binary.LittleEndian.Uint64(data[5:])
	return nil
}

type Dir struct {
	Type uint16
	Dev  uint32
	Qid
	Mode  uint32
	Atime uint32
	Mtime uint32
	Len   uint64
	Name  string
	Uid   string
	Gid   string
	Muid  string
}

func (d *Dir) Size() int {
	return 2 + 2 + 4 + 1 + 4 + 8 + 4 + 4 + 4 + 8 + 2 + len(d.Name) + 2 + len(d.Uid) + 2 + len(d.Gid) + 2 + len(d.Muid)
}

func (d *Dir) Encode(b []byte) error {
	//the length embedded in to a Dir does not include the
	//length var itself
	binary.LittleEndian.PutUint16(b, uint16(d.Size()-2))
	binary.LittleEndian.PutUint16(b[2:], d.Type)
	binary.LittleEndian.PutUint32(b[4:], d.Dev)
	d.Qid.Encode(b[8:])
	binary.LittleEndian.PutUint32(b[21:], d.Mode)
	binary.LittleEndian.PutUint32(b[25:], d.Atime)
	binary.LittleEndian.PutUint32(b[29:], d.Mtime)
	binary.LittleEndian.PutUint64(b[33:], d.Len)
	b = b[41:]

	n := PutStr(b, d.Name)
	b = b[n:]
	n = PutStr(b, d.Uid)
	b = b[n:]
	n = PutStr(b, d.Gid)
	b = b[n:]
	PutStr(b, d.Muid)

	return nil
}

func (d *Dir) Decode(data []byte) error {
	d.Type = binary.LittleEndian.Uint16(data[2:])
	d.Dev = binary.LittleEndian.Uint32(data[4:])
	d.Qid.Decode(data[8:])
	d.Mode = binary.LittleEndian.Uint32(data[21:])
	d.Atime = binary.LittleEndian.Uint32(data[25:])
	d.Mtime = binary.LittleEndian.Uint32(data[29:])
	d.Len = binary.LittleEndian.Uint64(data[33:])
	data = data[41:]

	var n int

	n, d.Name = GetStr(data)
	data = data[n:]
	n, d.Uid = GetStr(data)
	data = data[n:]
	n, d.Gid = GetStr(data)
	data = data[n:]
	_, d.Muid = GetStr(data)

	return nil
}
