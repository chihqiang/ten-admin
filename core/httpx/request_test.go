package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/rest"
	resthandler "github.com/chihqiang/ten-go/rest/handler"
	"github.com/chihqiang/ten-go/rest/token"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPathID(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	request.SetPathValue("id", "42")
	id, err := PathID(request)
	require.NoError(t, err)
	assert.Equal(t, int64(42), id)

	for _, raw := range []string{"", "abc", "0", "-1"} {
		request.SetPathValue("id", raw)
		_, err := PathID(request)
		assert.ErrorIs(t, err, rest.ErrBadRequest, "id=%q", raw)
	}
}

func TestCurrentUID(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	_, err := CurrentUID(request)
	assert.ErrorIs(t, err, rest.ErrUnauthorized)

	ctx := token.WithClaims(context.Background(), jwtlib.MapClaims{"uid": int64(7)})
	uid, err := CurrentUID(request.WithContext(ctx))
	require.NoError(t, err)
	assert.Equal(t, int64(7), uid)
}

func TestQueryInt(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/?page=2&size=abc", nil)
	assert.Equal(t, 2, QueryInt(request, "page"))
	assert.Equal(t, 0, QueryInt(request, "size"), "非法值回退为 0")
	assert.Equal(t, 0, QueryInt(request, "missing"))
}

func TestQueryStatus(t *testing.T) {
	cases := []struct {
		raw   string
		value int8
		ok    bool
	}{
		{"", 0, false},
		{"0", 0, true},
		{"1", 1, true},
		{"2", 0, false},
		{"abc", 0, false},
	}
	for _, tc := range cases {
		request := httptest.NewRequest(http.MethodGet, "/?status="+tc.raw, nil)
		value, ok := QueryStatus(request)
		assert.Equal(t, tc.ok, ok, "status=%q", tc.raw)
		assert.Equal(t, tc.value, value, "status=%q", tc.raw)
	}
}

func TestQueryTime(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet,
		"/?rfc3339=2026-11-24T10:00:00Z&datetime=2026-11-24+10%3A00%3A00&date=2026-11-24", nil)

	rfc3339, err := QueryTime(request, "rfc3339")
	require.NoError(t, err)
	assert.True(t, rfc3339.Equal(time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)))

	datetime, err := QueryTime(request, "datetime")
	require.NoError(t, err)
	assert.Equal(t, "2026-11-24 10:00:00", datetime.Format("2006-01-02 15:04:05"))

	date, err := QueryTime(request, "date")
	require.NoError(t, err)
	assert.Equal(t, "2026-11-24", date.Format("2006-01-02"))

	empty, err := QueryTime(request, "missing")
	require.NoError(t, err)
	assert.True(t, empty.IsZero())

	bad := httptest.NewRequest(http.MethodGet, "/?t=not-a-time", nil)
	_, err = QueryTime(bad, "t")
	assert.ErrorIs(t, err, rest.ErrBadRequest)
}

func TestRequestID(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	assert.Empty(t, RequestID(request))

	request.Header.Set(resthandler.RequestIDHeader, "from-header")
	assert.Equal(t, "from-header", RequestID(request))

	ctx := resthandler.ContextWithRequestID(context.Background(), "from-context")
	assert.Equal(t, "from-context", RequestID(request.WithContext(ctx)), "上下文优先")
}
