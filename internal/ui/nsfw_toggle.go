// Copyright 2018 Frédéric Guillot. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package ui // import "miniflux.app/v2/internal/ui"

import (
	"net/http"

	"miniflux.app/v2/internal/http/request"
	"miniflux.app/v2/internal/http/response"
)

func (h *handler) toggleNSFW(w http.ResponseWriter, r *http.Request) {
	if request.WebSession(r) == nil {
		response.JSONUnauthorized(w, r)
		return
	}
	if request.IsNSFWEnabled(r) {
		request.WebSession(r).SetNSFW("show")
	} else {
		request.WebSession(r).SetNSFW("hide")
	}
	response.JSON(w, r, "OK")
}
