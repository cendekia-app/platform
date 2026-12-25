package r2

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// importKey accepts only the permanent key returned by document.ClaimUpload.
func importKey(ctx context.Context, key string) bool {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || !durable.MatchString(key) {
		return false
	}
	id, ok := strings.CutPrefix(key, "units/"+scope.Unit.String()+"/importer.import/")
	if !ok {
		return false
	}
	parsed, err := value.ParseID(id)
	return err == nil && parsed != (value.ID{}) && parsed.String() == id
}
func (c *Client) OpenImport(ctx context.Context, key string) (io.ReadCloser, error) {
	if !importKey(ctx, key) {
		return nil, errInvalid
	}
	return c.request(ctx, http.MethodGet, key, nil)
}
func (c *Client) DeleteImport(ctx context.Context, key string) error {
	if !importKey(ctx, key) {
		return errInvalid
	}
	return c.Delete(ctx, key)
}
