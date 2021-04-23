package ninep

type Rerror struct {
	t   uint16
	Err string
}

func (r *Rerror) typ() byte            { return rerror }
func (r *Rerror) tag() uint16           { return r.t }
func (r *Rerror) size() int             { return 2 + len(r.Err) }
func (r *Rerror) encode(b []byte) error { putStr(b, r.Err); return nil }
func (r *Rerror) decode(b []byte) error { _, r.Err = getStr(b); return nil }
