package pokecache

import "testing"

func TestNew(t *testing.T) {
	v := NewCache()
	if v == nil {
		t.Errorf("Nothing returned from NewCache")
		t.Fail()
	}
}