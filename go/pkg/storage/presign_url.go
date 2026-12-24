//ff:func feature=storage type=util control=sequence
//ff:what PresignURL — do: outputs a presigned GET URL for bucket/key (default 3600 s)
package storage

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// PresignURL is the presign do (@func presignURL): it signs a GET for
// bucket/key valid for expires-in seconds (optional; <= 0 or absent means
// 3600) and writes it to the "url" output. endpoint is optional (MinIO etc.).
// A missing input, client setup failure or signing failure is an error.
func PresignURL(ctx tangine.Context, backing tangine.Backing) error {
	bucket, err := tangine.Arg[string](ctx, backing, "bucket")
	if err != nil {
		return err
	}
	key, err := tangine.Arg[string](ctx, backing, "key")
	if err != nil {
		return err
	}
	expiresIn, err := tangine.OptArg[int64](ctx, backing, "expires-in")
	if err != nil {
		return err
	}
	endpoint, err := tangine.OptArg[string](ctx, backing, "endpoint")
	if err != nil {
		return err
	}
	region, err := tangine.Arg[string](ctx, backing, "region")
	if err != nil {
		return err
	}
	gctx := tangine.GoContext(ctx)
	client, err := newS3Client(gctx, endpoint, region)
	if err != nil {
		return err
	}
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	presigner := s3.NewPresignClient(client)
	presigned, err := presigner.PresignGetObject(gctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(time.Duration(expiresIn)*time.Second))
	if err != nil {
		return err
	}
	return backing.Set(ctx, "url", presigned.URL)
}
