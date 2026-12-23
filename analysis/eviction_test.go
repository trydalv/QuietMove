package analysis

import "testing"

func TestLiveEviction(t *testing.T) {
	var c LiveCache
	for i := 0; i <= 8192; i++ {
		key := [32]byte{byte(i), byte(i >> 8)}
		c.store(key, Evaluation{})
		c.store(key, Evaluation{})
	}
	if _, ok := c.entries[[32]byte{}]; ok || len(c.entries) != 8192 {
		t.Fatal("wrong eviction")
	}
	if _, ok := c.entries[[32]byte{1}]; !ok {
		t.Fatal("lost recent entry")
	}
}
