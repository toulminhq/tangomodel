//ff:func feature=session type=util control=sequence
//ff:what TestMemorySessionSet — stores the JSON encoding, which Get decodes back; an unencodable value is an error
package session

import (
	"context"
	"testing"
	"time"
)

func TestMemorySessionSet(t *testing.T) {
	m := NewMemorySession()
	ctx := context.Background()
	if err := m.Set(ctx, "k", map[string]int{"a": 1}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if found, err := NewMemorySession().Get(ctx, "k", new(any)); found || err != nil {
		t.Fatal("independent session stores must not share records")
	}
	var got map[string]int
	if found, err := m.Get(ctx, "k", &got); !found || err != nil || got["a"] != 1 {
		t.Fatalf("decoded %v, %v, %v", got, found, err)
	}
	if err := m.Set(ctx, "bad", make(chan int), time.Minute); err == nil {
		t.Fatal("expected JSON error")
	}
}
