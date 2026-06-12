package builtin

import (
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/zalando/skipper/eskip"
	"github.com/zalando/skipper/proxy/proxytest"
)

func TestLuckyNumberArgs(t *testing.T) {
	for _, test := range []struct {
		title string
		args  []interface{}
		fail  bool
	}{{
		title: "valid no args",
		args:  []interface{}{},
		fail:  false,
	}, {
		title: "too many args",
		args:  []interface{}{"foo"},
		fail:  true,
	}, {
		title: "one arg",
		args:  []interface{}{42},
		fail:  true,
	}} {
		t.Run(test.title, func(t *testing.T) {
			_, err := (&luckyNumber{}).CreateFilter(test.args)
			if test.fail && err == nil {
				t.Error("fail to fail")
				return
			} else if err != nil && !test.fail {
				t.Error(err)
				return
			} else if test.fail {
				return
			}
		})
	}
}

func TestLuckyNumber(t *testing.T) {
	routes := `* -> luckyNumber() -> <shunt>`
	r := eskip.MustParse(routes)

	p := proxytest.New(MakeRegistry(), r...)
	defer p.Close()

	rsp, err := http.Get(p.URL)
	if err != nil {
		t.Error(err)
		return
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		t.Error("invalid status received")
		t.Log("got:     ", rsp.StatusCode)
		t.Log("expected:", http.StatusOK)
	}

	// Check that the x-lucky-number header is set
	luckyNumberHeader := rsp.Header.Get("x-lucky-number")
	if luckyNumberHeader == "" {
		t.Error("x-lucky-number header not set")
		return
	}

	// Check that it's a valid number between 0 and 100
	luckyNumber, err := strconv.Atoi(luckyNumberHeader)
	if err != nil {
		t.Error("x-lucky-number is not a valid integer")
		t.Log("got: ", luckyNumberHeader)
		return
	}

	if luckyNumber < 0 || luckyNumber > 100 {
		t.Error("x-lucky-number out of range")
		t.Log("got:     ", luckyNumber)
		t.Log("expected: 0-100")
	}

	// Check the body content
	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		t.Error(err)
		return
	}

	expectedBody := "look for your lucky number in the headers"
	if string(body) != expectedBody {
		t.Error("invalid body content")
		t.Log("got:     ", string(body))
		t.Log("expected:", expectedBody)
	}

	// Check Content-Type header
	contentType := rsp.Header.Get("Content-Type")
	if contentType != "text/plain" {
		t.Error("invalid content type")
		t.Log("got:     ", contentType)
		t.Log("expected: text/plain")
	}
}
