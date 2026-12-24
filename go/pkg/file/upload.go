//ff:func feature=file type=util control=sequence
//ff:what Upload — do: stores body under key in the default FileModel and outputs the key
package file

import (
	"strings"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Upload is the file-upload do (@func upload): it stores body under key in
// the FileModel set by Init and writes key to the "key" output. A missing
// input or a storage failure is returned as an error.
// Calling it before Init (no model configured) returns an error.
func Upload(ctx tangine.Context, backing tangine.Backing) error {
	key, err := tangine.Arg[string](ctx, backing, "key")
	if err != nil {
		return err
	}
	body, err := tangine.Arg[string](ctx, backing, "body")
	if err != nil {
		return err
	}
	model, err := requireModel()
	if err != nil {
		return err
	}
	if err := model.Upload(tangine.GoContext(ctx), key, strings.NewReader(body)); err != nil {
		return err
	}
	return backing.Set(ctx, "key", key)
}
