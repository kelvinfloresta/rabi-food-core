package errs

import "net/http"

var (
	ErrProductCreateFailed = newErr("PRODUCT_CREATE_FAILED", http.StatusInternalServerError)
	ErrProductPatchFailed  = newErr("PRODUCT_PATCH_FAILED", http.StatusInternalServerError)
)
