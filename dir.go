package ninep

import "encoding/binary"

//Qid is the unique identification for a file.
type Qid struct {
	Path uint64 //Unique ID of specific file to a specific server.
	Vers uint32 //The version of the file, incremented for each change.
	Type byte   //The type of the file.
}

func (q *Qid) size() int { return 8 + 4 + 1 }

func (q *Qid) encode(b []byte) error {
	b[0] = q.Type
	binary.LittleEndian.PutUint32(b[1:], q.Vers)
	binary.LittleEndian.PutUint64(b[5:], q.Path)
	return nil
}

func (q *Qid) decode(data []byte) error {
	q.Type = data[0]
	q.Vers = binary.LittleEndian.Uint32(data[1:])
	q.Path = binary.LittleEndian.Uint64(data[5:])
	return nil
}

//Dir contains all of the meta information for a file
//or directory.
type Dir struct {
	Qid
	Mode  uint32 //Unix permissions
	Atime uint32 //Unix time of last access
	Mtime uint32 //Unix time of last modification
	Len   uint64 //Length of file, directories set this to 0
	Name  string //Filename
	Uid   string //User Owner
	Gid   string //Group owner
	Muid  string //User that last modified this file
}

func (d *Dir) size() int {
	return 2 + 2 + 4 + 1 + 4 + 8 + 4 + 4 + 4 + 8 + 2 + len(d.Name) + 2 + len(d.Uid) + 2 + len(d.Gid) + 2 + len(d.Muid)
}

func (d *Dir) encode(b []byte) error {
	//the length embedded in to a Dir does not include the
	//length var itself
	binary.LittleEndian.PutUint16(b, uint16(d.size()-2))
	d.Qid.encode(b[8:])
	binary.LittleEndian.PutUint32(b[21:], d.Mode)
	binary.LittleEndian.PutUint32(b[25:], d.Atime)
	binary.LittleEndian.PutUint32(b[29:], d.Mtime)
	binary.LittleEndian.PutUint64(b[33:], d.Len)
	b = b[41:]

	n := putStr(b, d.Name)
	b = b[n:]
	n = putStr(b, d.Uid)
	b = b[n:]
	n = putStr(b, d.Gid)
	b = b[n:]
	putStr(b, d.Muid)

	return nil
}

func (d *Dir) decode(data []byte) error {
	d.Qid.decode(data[8:])
	d.Mode = binary.LittleEndian.Uint32(data[21:])
	d.Atime = binary.LittleEndian.Uint32(data[25:])
	d.Mtime = binary.LittleEndian.Uint32(data[29:])
	d.Len = binary.LittleEndian.Uint64(data[33:])
	data = data[41:]

	var n int

	n, d.Name = getStr(data)
	data = data[n:]
	n, d.Uid = getStr(data)
	data = data[n:]
	n, d.Gid = getStr(data)
	data = data[n:]
	_, d.Muid = getStr(data)

	return nil
}
