//ff:type feature=storage type=model
//ff:what Funcs — the storage package's TANGDOWN-callable functions (UploadFile, DeleteFile, PresignURL)
package storage

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
var Funcs = tangine.Registry{
	"UploadFile": {Fn: UploadFile, Usage: `
in:
  bucket: string
  key: string
  data: "[]byte"
  content-type: string
  endpoint: string
  region: string
out:
  url: string
`},
	"DeleteFile": {Fn: DeleteFile, Usage: `
in:
  bucket: string
  key: string
  endpoint: string
  region: string
`},
	"PresignURL": {Fn: PresignURL, Usage: `
in:
  bucket: string
  key: string
  expires-in: int64
  endpoint: string
  region: string
out:
  url: string
`},
}
