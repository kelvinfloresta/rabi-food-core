package errs

import "net/http"

var ErrCategoryDeleteFailed = newErr("CATEGORY_DELETE_FAILED", http.StatusInternalServerError)
