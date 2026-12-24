//ff:func feature=session type=util control=sequence
//ff:what Delete — do: removes key from the session model
package session

import "github.com/tangine/tangine/go/pkg/tangine"

// @func delete
// @description 세션에서 key를 삭제한다

// Delete is a do: it removes key from the package model (see Init). A key
// that is absent is not an error. A missing or mistyped input, or a model
// failure, is returned as an error.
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
