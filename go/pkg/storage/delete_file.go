//ff:func feature=storage type=util control=sequence
//ff:what DeleteFile — do: deletes bucket/key from S3-compatible storage (already missing is success)
package storage

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// DeleteFile is the object-delete do (@func deleteFile): it deletes
// bucket/key, using endpoint (optional; MinIO etc.) when given. A missing
// input, client setup failure or DeleteObject failure is an error; a key that
// is already missing (NoSuchKey or 404) is success, so deleting is
// idempotent (HTTP 204 either way).
func DeleteFile(ctx tangine.Context, backing tangine.Backing) error {
	bucket, err := tangine.Arg[string](ctx, backing, "bucket")
	if err != nil {
		return err
	}
	key, err := tangine.Arg[string](ctx, backing, "key")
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
	_, err = client.DeleteObject(gctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if isNotFound(err) {
		return nil
	}
	return err
}
