package posting_test
import ("testing"; "github.com/LYH2263/go-posting-idx/internal/posting")
func TestDedupe(t *testing.T) {
	var l posting.List
	l.Add(1); l.Add(1)
	if l.Len() != 1 { t.Fatalf("len=%d", l.Len()) }
}
