package gale

import (
	"context"
	"errors"
	"net/http"

	httpkit "github.com/Rethunk-Tech/go-httpkit"
	"github.com/Rethunk-Tech/go-modmanagers/galefile"
)

// CodeID is galefile.CodeID.
func CodeID(text string) (id string, ok bool) { return galefile.CodeID(text) }

// Client reads sync codes from Gale's server.
type Client struct {
	HTTP      *http.Client // nil means http.DefaultClient; redirects are followed (to Thunderstore), never from https to http
	BaseURL   string       // "" means https://gale.kesomannen.com/api
	UserAgent string
	MaxBytes  int64 // 0 means 128 MiB
}

// FetchCode downloads the .r2z body for id (GET /profile/<id>). The server answers with a redirect to the
// profile on Thunderstore and needs no account. A non-200 answer is a *httpkit.StatusError (httpkit.ErrNotFound,
// httpkit.ErrRateLimited match it); a body over MaxBytes is safefs.ErrTooLarge. The deadline is the caller's
// context.
func (c Client) FetchCode(ctx context.Context, id string) ([]byte, error) {
	id, ok := CodeID(id)
	if !ok {
		return nil, errors.New("not a Gale sync id")
	}
	base := c.BaseURL
	if base == "" {
		base = "https://gale.kesomannen.com/api"
	}
	limit := c.MaxBytes
	if limit == 0 {
		limit = 128 << 20
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/profile/"+id, nil)
	if err != nil {
		return nil, err
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	return httpkit.DoCapped(httpkit.WithRedirect(c.HTTP, httpkit.NoDowngrade), req, limit, nil)
}
