// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package requestconfig

import (
	"fmt"
	"net/url"
	"strings"
)

func checkPathSegments(u *url.URL) error {
	for segment := range strings.SplitSeq(u.EscapedPath(), "/") {
		if segment == "." || segment == ".." {
			return fmt.Errorf("requestconfig: path segment %q is not allowed", segment)
		}
	}
	return nil
}
