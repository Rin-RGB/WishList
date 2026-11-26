package core_request

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"Wishlist/internal/core/errors"
)

func DecodeAndValidate(r *http.Request, dest any, validator Validator) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return fmt.Errorf("%w: %w", core_errors.ErrInvalidJSON, err)
	}

	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		if err == nil {
			return core_errors.ErrInvalidJSON
		}
		return fmt.Errorf("%w: %w", core_errors.ErrInvalidJSON, err)
	}

	if err := validator.Struct(dest); err != nil {
		return fmt.Errorf("%w: %w", core_errors.ErrInvalidRequest, err)
	}
	return nil
}
