//ff:func feature=session type=util control=iteration dimension=1
//ff:what TestSet — stores key/value with ttl seconds; each missing input is an error; before Init it is an error
package session

import (
	"context"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestSet(t *testing.T) {
	Init(NewMemorySession())
	ctx := tangine.NewContext()
	key := tangine.InSpec{Name: "key", Value: "k"}
	value := tangine.InSpec{Name: "value", Value: "v"}
	ttl := tangine.InSpec{Name: "ttl", Value: int64(60)}
	if err := Set(ctx, tangine.Backing{key, value, ttl}); err != nil {
		t.Fatal(err)
	}
	var got string
	if _, _ = defaultModel.Get(context.Background(), "k", &got); got != "v" {
		t.Fatalf("stored %q", got)
	}
	for _, backing := range []tangine.Backing{{value, ttl}, {key, ttl}, {key, value}} {
		if err := Set(ctx, backing); err == nil {
			t.Fatalf("expected error for %v", backing)
		}
	}
	Init(nil)
	if err := Set(ctx, tangine.Backing{key, value, ttl}); err == nil {
		t.Fatal("before Init: want error")
	}
}
