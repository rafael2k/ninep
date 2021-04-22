package ninep

type Rerror struct {
	tag uint16
	Err string
}

func (r *Rerror) Type() byte            { return rerror }
func (r *Rerror) Tag() uint16           { return r.tag }
func (r *Rerror) Size() int             { return 2 + len(r.Err) }
func (r *Rerror) Encode(b []byte) error { putStr(b, r.Err); return nil }
func (r *Rerror) Decode(b []byte) error { _, r.Err = getStr(b); return nil }
