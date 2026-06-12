package builtin

import (
	"bytes"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/zalando/skipper/filters"
)

type luckyNumberSpec struct{}

type luckyNumber struct{}

// NewLuckyNumber creates a filter spec for the luckyNumber() filter.
//
// The filter responds with status 200, a random number between 0 and 100
// in the X-Lucky-Number header, and the body
// "look for your lucky number in the headers".
//
// Eskip example:
//
//	r: * -> luckyNumber() -> <shunt>;
func NewLuckyNumber() filters.Spec {
	return &luckyNumberSpec{}
}

func (s *luckyNumberSpec) Name() string { return filters.LuckyNumberName }

func (s *luckyNumberSpec) CreateFilter(args []interface{}) (filters.Filter, error) {
	if len(args) != 0 {
		return nil, filters.ErrInvalidFilterParameters
	}
	return &luckyNumber{}, nil
}

const luckyNumberBody = "look for your lucky number in the headers"

func (f *luckyNumber) Request(ctx filters.FilterContext) {
	n := rand.IntN(101)
	ctx.Serve(&http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Content-Type":   []string{"text/plain"},
			"X-Lucky-Number": []string{strconv.Itoa(n)},
		},
		Body: io.NopCloser(bytes.NewBufferString(luckyNumberBody)),
	})
}

func (f *luckyNumber) Response(filters.FilterContext) {}
