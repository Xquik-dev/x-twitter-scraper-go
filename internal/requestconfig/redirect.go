// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package requestconfig

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

var originHeaders = []string{"Authorization", "Cookie", "Idempotency-Key", "Proxy-Authorization", "X-Api-Key"}

func withScopedRedirects(client *http.Client) *http.Client {
	scoped := *client
	scoped.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		leftOrigin := slices.ContainsFunc(via, func(hop *http.Request) bool { return !sameOrigin(hop.URL, req.URL) })
		if leftOrigin {
			for _, name := range originHeaders {
				req.Header.Del(name)
			}
		}
		if client.CheckRedirect != nil {
			if err := client.CheckRedirect(req, via); err != nil {
				return err
			}
		} else if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		if leftOrigin && req.Body != nil && req.Body != http.NoBody {
			return errors.New("cannot resend a request body to another origin after a redirect")
		}
		return nil
	}
	return &scoped
}

func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
}

func port(u *url.URL) string {
	if explicit := u.Port(); explicit != "" {
		return explicit
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}
