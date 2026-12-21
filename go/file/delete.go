//ff:func feature=file type=util control=sequence
//ff:what Delete — do: removes key from the default FileModel
package file

import "github.com/tangine/tangine/go/pkg/tangine"

// Delete is the file-delete do (@func delete): it removes key from the
// FileModel set by Init. A file that is already missing is success (HTTP
// 204 either way); a missing input or another storage failure is returned
// as an error.
// Calling it before Init (no model configured) returns an error.
func Delete(ctx tangine.Context, backing tangine.Backing) error {
	key, err := tangine.Arg[string](ctx, backing, "key")
	if err != nil {
		return err
	}
	model, err := requireModel()
	if err != nil {
		return err
	}
	return model.Delete(tangine.GoContext(ctx), key)
}
