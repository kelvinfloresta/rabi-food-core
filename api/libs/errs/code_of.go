package errs

import "errors"

// CodeOf returns the first code in the error's chain, or INTERNAL_ERROR when there is none.
func CodeOf(err error) string {
	if apiError, ok := errors.AsType[*ApiError](err); ok {
		return apiError.Code
	}

	return ErrInternal.Code
}
