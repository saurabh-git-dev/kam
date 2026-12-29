package assistant

import "testing"

func TestDeclares(t *testing.T) {
	for line, want := range map[string]bool{
		"func (s Service) Run(ctx context.Context) error {": true, "export async function load() {": true, "  def read(self):": true,
		"type Answer struct {": true, "pub fn main() {": true, "## Steps": true, "-- name: SessionNotes :many": true,
		"	return funcs": false, "	x := typeOf(y)": false, "// func in a comment": false, "constant := 3": false,
	} {
		if declares.MatchString(line) != want {
			t.Errorf("%q: want %v", line, want)
		}
	}
}
