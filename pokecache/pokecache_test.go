package pokecache

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	v := NewCache(30 * time.Second)
	if v == nil {
		t.Errorf("Nothing returned from NewCache")
		t.Fail()
	}
}