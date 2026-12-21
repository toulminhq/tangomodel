//ff:type feature=file type=model
//ff:what Funcs — the file package's TANGDOWN-callable functions (Records, Upload, Download, Delete)
package file

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
var Funcs = tangine.Registry{
	"Records": {Fn: Records, Usage: `
in:
  key: string
  format: string
  start: int64
  end: int64
  header: bool
out:
  result: any
`},
	"Upload": {Fn: Upload, Usage: `
in:
  key: string
  body: string
out:
  key: string
`},
	"Download": {Fn: Download, Usage: `
in:
  key: string
out:
  body: string
`},
	"Delete": {Fn: Delete, Usage: `
in:
  key: string
`},
}
