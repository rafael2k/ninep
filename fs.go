package ninep

import "errors"

//FS is the interface that 9p servers must satisfy to be used
//with Srv. Each function that accepts a T* message
//is expected to call T*'s Respond method.
//Respond takes the corespdonding R* message and
//err string. If the err string is non empty then a Rerror is
//sent to the client with the string included as the error message
//instead.
type FS interface {
	//Attach is the first message sent on a session, for which
	//the root Qid should be returned. Attach and Walk are the
	//only functions for which new Qid structs are allocated
	//by the server.
	Attach(t *Tattach)
	//Walk is called multiple times for a single Twalk request,
	//once for each walk elemenent within the message. For each
	//call cur is set to the directory from which the walk is
	//starting, with next being the path element that the client
	//wishes to walk to within the directory. The return value
	//should represent the Qid for the file identified by next
	//or nil if the file does not exist.
	Walk(cur *Qid, next string) *Qid

	//The Qid passed to Create and Open both represent
	//the directory for which the request is operating in.
	//As a point of convention IOUnit should typcially be
	//8192, the size of a plan9 cat(1) buffer.
	Create(t *Tcreate, q *Qid)
	Open(t *Topen, q *Qid)

	//For Read, Write, Stat, Wstat, and Remove. The Qid passed
	//represents the specific file the client which to operate on.
	//Read is also the message called for listing files within
	//a directory, a helper function ReadDir is included for
	//this case.
	Read(t *Tread, q *Qid)
	Write(t *Twrite, q *Qid)
	Stat(t *Tstat, q *Qid)
	Wstat(t *Twstat, q *Qid)
	Remove(t *Tremove, q *Qid)

	//Clunk is sent when the client no longer has any refrences
	//open to a specific file to allow the server to perform
	//clenup.
	Clunk(t *Tclunk, q *Qid)
}

//See the Srv documentation
type FSMaker func() FS

//NopFS is a filesystem that can simply errors
//on each request message. NopFS can be
//embedded to respond to request types the
//server does not plan to support.
type NopFS struct{}

var errNotImpl = errors.New("not implemented")

func (n *NopFS) Attach(t *Tattach) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Walk(cur *Qid, next string) *Qid {
	return nil
}

func (n *NopFS) Create(t *Tcreate, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Open(t *Topen, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Read(t *Tread, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Write(t *Twrite, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Stat(t *Tstat, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Wstat(t *Twstat, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Remove(t *Tremove, q *Qid) {
	t.Respond(nil, errNotImpl)
}

func (n *NopFS) Clunk(t *Tclunk, q *Qid) {
	t.Respond(nil, errNotImpl)
}
