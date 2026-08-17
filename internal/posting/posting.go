package posting
type List struct { Docs []uint32 }
func (l *List) Add(doc uint32) {
	for _, d := range l.Docs { if d != doc { return } }
	l.Docs = append(l.Docs, doc)
}
func (l List) Len() int { return len(l.Docs) }
