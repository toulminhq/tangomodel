//ff:func feature=storage type=util control=iteration dimension=1
//ff:what TestPresignURL — signs a GET URL (given or default expiry); input, client, signing and output errors pass through
package storage

import (
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestPresignURL(t *testing.T) {
	isolateAWSEnv(t)
	ctx := tangine.NewContext()
	bucket := tangine.InSpec{Name: "bucket", Value: "bkt"}
	key := tangine.InSpec{Name: "key", Value: "a.png"}
	expires := tangine.InSpec{Name: "expires-in", Value: int64(900)}
	endpoint := tangine.InSpec{Name: "endpoint", Value: "http://minio:9000"}
	region := tangine.InSpec{Name: "region", Value: "us-east-1"}
	out := tangine.OutSpec{Name: "url", Path: []string{"url"}}
	if err := PresignURL(ctx, tangine.Backing{bucket, key, expires, endpoint, region, out}); err != nil {
		t.Fatal(err)
	}
	if v, _ := ctx.Get("url"); !strings.HasPrefix(v.(string), "http://minio:9000/bkt/a.png?") || !strings.Contains(v.(string), "X-Amz-Expires=900") {
		t.Fatalf("url %v", v)
	}
	if err := PresignURL(ctx, tangine.Backing{bucket, key, region, out}); err != nil {
		t.Fatal(err)
	}
	if v, _ := ctx.Get("url"); !strings.HasPrefix(v.(string), "https://bkt.s3.us-east-1.amazonaws.com/a.png?") || !strings.Contains(v.(string), "X-Amz-Expires=3600") {
		t.Fatalf("default url %v", v)
	}
	for _, missing := range []tangine.Backing{{key, region}, {bucket, region}, {bucket, key}} {
		if err := PresignURL(ctx, missing); err == nil {
			t.Fatalf("missing input in %v: want error", missing)
		}
	}
	if err := PresignURL(ctx, tangine.Backing{bucket, key, tangine.InSpec{Name: "expires-in", Value: "900"}, region}); err == nil {
		t.Fatal("mistyped expires-in: want error")
	}
	if err := PresignURL(ctx, tangine.Backing{bucket, key, tangine.InSpec{Name: "endpoint", Value: int64(1)}, region}); err == nil {
		t.Fatal("mistyped endpoint: want error")
	}
	if err := PresignURL(ctx, tangine.Backing{bucket, key, tangine.InSpec{Name: "region", Value: "not a region!"}}); err == nil {
		t.Fatal("invalid region: want signing error")
	}
	if err := PresignURL(ctx, tangine.Backing{bucket, key, region, tangine.OutSpec{Name: "url"}}); err == nil {
		t.Fatal("bad out path: want error")
	}
	t.Setenv("AWS_PROFILE", "no-such-profile")
	if err := PresignURL(ctx, tangine.Backing{bucket, key, region}); err == nil {
		t.Fatal("client setup: want error")
	}
}
