package binding

import (
	"net/http"

	"github.com/bonnyped/catalog-service/internal/pkg/http/httph"
)

type jsonBinding struct{}

func (jsonBinding) Name() string {
	return "JSON"
}

func (jsonBinding) Bind(req *http.Request, obj any) error {
	if req == nil || req.Body == nil {
		return &bindingError{"invalid request"}
	}

	if err := httph.DecodeJSON(req, obj); err != nil {
		return &bindingError{"invalid request"}
	}

	if err := validate(obj); err != nil {
		return &bindingError{err.Error()}
	}

	return nil
}
