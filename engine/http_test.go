package engine_test

import (
	"net/http/httptest"

	"github.com/Bz-Lxt/eventmesh/engine"
	"github.com/Bz-Lxt/eventmesh/httpapi"
)

func doReq(m *engine.Mesh, method, path string, body []byte) *httptest.ResponseRecorder {
	srv := httpapi.New(m, ":0")
	req := httptest.NewRequest(method, path, bytesReader(body))
	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)
	return rr
}