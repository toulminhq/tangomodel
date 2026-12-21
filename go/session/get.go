//ff:func feature=session type=util control=sequence
//ff:what Get — report session presence separately from its string value.
package session

import "github.com/tangine/tangine/go/pkg/tangine"

// Get writes found=false and an empty value for missing and expired keys.
// A stored empty string is present. Backend and decode errors stop the flow.
func Get(ctx tangine.Context, backing tangine.Backing) error {
	key, err := tangine.Arg[string](ctx, backing, "key")
	if err != nil {
		return err
	}
	model, err := requireModel()
	if err != nil {
		return err
	}
	var value string
	found, err := model.Get(tangine.GoContext(ctx), key, &value)
	if err != nil {
		return err
	}
	if err := backing.Set(ctx, "found", found); err != nil {
		return err
	}
	if !found {
		value = ""
	}
	return backing.Set(ctx, "value", value)
}
