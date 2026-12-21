//ff:func feature=storage type=util control=sequence
//ff:what UploadFile — do: puts data into an S3-compatible bucket and outputs the object URL
package storage

import (
	"bytes"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// UploadFile is the object-upload do (@func uploadFile): it puts data with
// content-type under bucket/key and writes the object URL to the "url"
// output — https://<bucket>.s3.<region>.amazonaws.com/<key>, or
// <endpoint>/<bucket>/<key> when endpoint (optional; MinIO etc.) is given.
// A missing input, client setup failure or PutObject failure is an error.
func UploadFile(ctx tangine.Context, backing tangine.Backing) error {
	bucket, err := tangine.Arg[string](ctx, backing, "bucket")
	if err != nil {
		return err
	}
	key, err := tangine.Arg[string](ctx, backing, "key")
	if err != nil {
		return err
	}
	data, err := tangine.Arg[[]byte](ctx, backing, "data")
	if err != nil {
		return err
	}
	contentType, err := tangine.Arg[string](ctx, backing, "content-type")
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
	_, err = client.PutObject(gctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", bucket, region, key)
	if endpoint != "" {
		url = fmt.Sprintf("%s/%s/%s", endpoint, bucket, key)
	}
	return backing.Set(ctx, "url", url)
}
