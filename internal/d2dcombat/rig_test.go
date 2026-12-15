package d2dcombat

import (
	"reflect"
	"testing"
)

// The fighter's input offers BeltPut (combat.beltPutter) and sends the d2d verb (fake server, no game).
func TestInputBeltPut(t *testing.T) {
	in, srv := newInput(t)
	var _ interface {
		BeltPut(id uint32, box int) error
	} = in
	if err := in.BeltPut(77, 3); err != nil {
		t.Fatal(err)
	}
	if got, want := srv.Lines(), []string{"cmd belt put 77 3"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("lines %q, want %q", got, want)
	}
}
