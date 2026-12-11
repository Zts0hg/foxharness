//go:build !unix

package packageconfig

import "os"

/*
resourceReadFlags supplies ordinary opened-root reads on non-Unix platforms.
*/
const resourceReadFlags = os.O_RDONLY
