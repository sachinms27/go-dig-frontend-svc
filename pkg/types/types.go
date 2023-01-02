package types

import (
	"github.com/go-chi/render"
	"net/http"
)

// DnsQueryHistory contains a list of DNS Queries from history ordered by timestamp
type DnsQueryHistory struct {
	// A list of Queries
	Queries []*DnsQuery `json:"query_history"`
	// timestamp of last dns query
	// unix time nano second precision
	NextLastQueryTimeStamp *int64 `json:"next_query_time_stamp,omitempty" example:"10e9"`
} // @name DnsQueryHistory

// Render implements the github.com/go-chi/render.Renderer interface
func (a *DnsQueryHistory) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type DnsQuery struct {
	Id         uint   `gorm:"primary_key" json:"id,omitempty"`
	DomainName string `gorm:"type:VARCHAR(255)" json:"domain_name,omitempty"`
	Type       string `gorm:"type:VARCHAR(255)" json:"type,omitempty"`
	Timestamp  int64  `gorm:"autoUpdateTime:nano,index" json:"timestamp,omitempty"` //nanosecond precision
}

// ErrResponse renderer type for handling all sorts of errors.
type ErrResponse struct {
	Err            error `json:"-"` // low-level runtime error
	HTTPStatusCode int   `json:"-"` // http response status code

	StatusText string `json:"status" example:"Resource not found."`                                      // user-level status message
	AppCode    int64  `json:"code,omitempty" example:"404"`                                              // application-specific error code
	ErrorText  string `json:"error,omitempty" example:"The requested resource was not found on the app"` // application-level error message, for debugging
} // @name ErrorResponse

// Render implements the github.com/go-chi/render.Renderer interface for ErrResponse
func (e *ErrResponse) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, e.HTTPStatusCode)
	return nil
}

// ErrInvalidRequest returns a structured http response for invalid requests
func ErrInvalidRequest(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusBadRequest,
		StatusText:     "Invalid request.",
		ErrorText:      err.Error(),
	}
}

// ErrRender returns a structured http response in case of rendering errors
func ErrRender(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusUnprocessableEntity,
		StatusText:     "Error rendering response.",
		ErrorText:      err.Error(),
	}
}

// ErrNotFound returns a structured http response if a resource couln't be found
func ErrNotFound() render.Renderer {
	return &ErrResponse{
		HTTPStatusCode: http.StatusNotFound,
		StatusText:     "Resource not found.",
	}
}

// ErrInternalServerError returns a structured http response for internal server error
func ErrInternalServerError(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusInternalServerError,
		StatusText:     "retry",
		ErrorText:      err.Error(),
	}
}
