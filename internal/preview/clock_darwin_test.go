package preview

import (
	"testing"
	"time"
)

func TestSonomaBootSource(t *testing.T) {
	id, a, e := bootSample()
	if e != nil || id == "" || a <= 0 {
		t.Fatal("macOS boot sample", e)
	}
	time.Sleep(10 * time.Millisecond)
	next, b, e := bootSample()
	if e != nil || id != next || b <= a {
		t.Fatal("unstable macOS boot clock", e)
	}
}
