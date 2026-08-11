package http

import (
	"errors"
	stdhttp "net/http"
	"testing"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/stretchr/testify/require"
)

// TestLicenseRequiredError covers the contract the transport layer relies on:
// the error must carry its own status code (the generic encoder reads
// kithttp.StatusCoder to decide the response status) and must report itself as
// a client error, or a 402 would be logged and counted as a server fault.
func TestLicenseRequiredError(t *testing.T) {
	t.Run("message names the feature when a cause is set", func(t *testing.T) {
		err := &LicenseRequiredError{Cause: "vulnerability exposure chart"}
		require.Equal(t, "vulnerability exposure chart requires Fleet Premium license", err.Error())
	})

	t.Run("message falls back to the generic form", func(t *testing.T) {
		err := &LicenseRequiredError{}
		require.Equal(t, "Requires Fleet Premium license", err.Error())
	})

	t.Run("is a 402 client error", func(t *testing.T) {
		err := &LicenseRequiredError{Cause: "some feature"}
		require.Equal(t, stdhttp.StatusPaymentRequired, err.StatusCode())
		require.True(t, err.IsClientError())
	})

	t.Run("status code survives wrapping", func(t *testing.T) {
		// The transport encoder resolves the status with errors.As, so a wrapped
		// license error must still produce 402 rather than falling through to 500.
		wrapped := errors.Join(errors.New("outer"), &LicenseRequiredError{Cause: "some feature"})

		var sce kithttp.StatusCoder
		require.ErrorAs(t, wrapped, &sce)
		require.Equal(t, stdhttp.StatusPaymentRequired, sce.StatusCode())

		var licErr *LicenseRequiredError
		require.ErrorAs(t, wrapped, &licErr)
	})
}
