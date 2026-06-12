package builtin

import (
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/zalando/skipper/eskip"
	"github.com/zalando/skipper/proxy/proxytest"
)

func TestLuckyNumberCreateFilter(t *testing.T) {
	for _, test := range []struct {
		title string
		args  []interface{}
		fail  bool
	}{{
		title: "no args",
		args:  []interface{}{},
	}, {
		title: "unexpected args",
		args:  []interface{}{"foo"},
		fail:  true,
	}} {
		t.Run(test.title, func(t *testing.T) {
			_, err := (&luckyNumberSpec{}).CreateFilter(test.args)
			if test.fail && err == nil {
				t.Error("expected failure but got none")
			} else if !test.fail && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestLuckyNumber(t *testing.T) {
	r := eskip.MustParse(`* -> luckyNumber() -> <shunt>`)
	p := proxytest.New(MakeRegistry(), r...)
	defer p.Close()

	rsp, err := http.Get(p.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", rsp.StatusCode)
	}

	luckyHeader := rsp.Header.Get("X-Lucky-Number")
	if luckyHeader == "" {
		t.Fatal("X-Lucky-Number header missing")
	}

	n, err := strconv.Atoi(luckyHeader)
	if err != nil {
		t.Fatalf("X-Lucky-Number is not a number: %s", luckyHeader)
	}

	if n < 0 || n > 100 {
		t.Errorf("X-Lucky-Number %d is not in range [0, 100]", n)
	}

	if ct := rsp.Header.Get("Content-Type"); ct != "text/plain" {
		t.Errorf("expected Content-Type text/plain, got %s", ct)
	}

	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		t.Fatal(err)
	}

	if string(body) != "look for your lucky number in the headers" {
		t.Errorf("unexpected body: %s", string(body))
	}
}
