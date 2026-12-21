//ff:type feature=cache type=model
//ff:what Funcs — the cache package's TANGDOWN-callable functions (Set, Get, Delete)
package cache

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
var Funcs = tangine.Registry{
	"Set": {Fn: Set, Usage: `
in:
  key: string
  value: string
  ttl: int64
`},
	"Get": {Fn: Get, Usage: `
in:
  key: string
out:
  value: string
`},
	"Delete": {Fn: Delete, Usage: `
in:
  key: string
`},
}
