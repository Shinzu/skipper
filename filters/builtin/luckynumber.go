package builtin

import (
	"bytes"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/zalando/skipper/filters"
)

type luckyNumber struct {
	rand *rand.Rand
}

// NewLuckyNumber creates a filter spec for the luckyNumber() filter.
//
// Usage of the filter:
//
//	r: * -> luckyNumber() -> <shunt>;
//
// It accepts no arguments. The filter generates a random number between
// 0 and 100, sets it as the "x-lucky-number" response header, and returns
// the body "look for your lucky number in the headers".
//
// The filter shunts the request with status code 200.
func NewLuckyNumber() filters.Spec {
	return &luckyNumber{}
}

func (l *luckyNumber) Name() string { return filters.LuckyNumberName }

func (l *luckyNumber) CreateFilter(args []interface{}) (filters.Filter, error) {
	if len(args) != 0 {
		return nil, filters.ErrInvalidFilterParameters
	}

	return &luckyNumber{rand: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))}, nil
}

func (l *luckyNumber) Request(ctx filters.FilterContext) {
	// Generate random number between 0 and 100
	luckyNum := l.rand.IntN(101)
	luckyNumStr := strconv.Itoa(luckyNum)

	body := "look for your lucky number in the headers"

	ctx.Serve(&http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Content-Type":   []string{"text/plain"},
			"Content-Length": []string{strconv.Itoa(len(body))},
			"x-lucky-number": []string{luckyNumStr},
		},
		Body: io.NopCloser(bytes.NewBufferString(body)),
	})
}

func (l *luckyNumber) Response(filters.FilterContext) {}
