package extension

import "testing"

func TestPoint(t *testing.T) {
	var p Point[int]
	p.Name = "numbers"
	p.Implement("b", 2)
	p.Implement("a", 1)
	all := p.All()
	if len(all) != 2 || all[0] != (Kinded[int]{"b", 2}) || all[1] != (Kinded[int]{"a", 1}) {
		t.Fatal("not in the order they registered", all)
	}
	defer func() {
		if recover() == nil {
			t.Error("a kind implemented the point twice")
		}
	}()
	p.Implement("a", 3)
}
