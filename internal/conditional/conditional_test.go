package conditional

import (
	"errors"
	"strings"
	"testing"
)

func TestETagGenerators(t *testing.T) {
	weak := GetEtagWeak([]byte("hello"))
	if !strings.HasPrefix(string(weak), `W/"`) || !strings.HasSuffix(string(weak), `"`) {
		t.Errorf("GetEtagWeak = %q, want W/\"...\"", weak)
	}
	if weak != GetEtagWeak([]byte("hello")) {
		t.Errorf("GetEtagWeak not deterministic")
	}
	if weak == GetEtagWeak([]byte("world")) {
		t.Errorf("GetEtagWeak collision for distinct inputs")
	}

	strongBytes := GetEtagStrongBytes([]byte("hello"))
	if !strings.HasPrefix(string(strongBytes), `"`) || strings.HasPrefix(string(strongBytes), `W/`) || len(strongBytes) != 66 {
		t.Errorf("GetEtagStrongBytes = %q (len %d), want 66-char quoted sha256", strongBytes, len(strongBytes))
	}

	strongLit := GetEtagStrongLiteral("abc123")
	if strongLit != `"abc123"` {
		t.Errorf("GetEtagStrongLiteral = %q, want %q", strongLit, `"abc123"`)
	}

	type payload struct {
		Name string
		Size int
	}
	s1, err := GetEtagStrong(payload{Name: "a", Size: 1})
	if err != nil {
		t.Fatalf("GetEtagStrong: %v", err)
	}
	s2, err := GetEtagStrong(payload{Name: "a", Size: 1})
	if err != nil {
		t.Fatalf("GetEtagStrong: %v", err)
	}
	s3, err := GetEtagStrong(payload{Name: "b", Size: 1})
	if err != nil {
		t.Fatalf("GetEtagStrong: %v", err)
	}
	if s1 != s2 || s1 == s3 || len(s1) != 66 {
		t.Errorf("GetEtagStrong mismatch: s1=%q s2=%q s3=%q", s1, s2, s3)
	}

	if _, err := GetEtagStrong(make(chan int)); err == nil {
		t.Errorf("GetEtagStrong(chan) expected error, got nil")
	}
}

func TestETagMatchWeak(t *testing.T) {
	weak := GetEtagWeak([]byte("doc"))
	strong := GetEtagStrongBytes([]byte("doc"))
	other := GetEtagStrongBytes([]byte("other"))

	tests := []struct {
		name   string
		client []string
		server string
		want   bool
	}{
		{"exact weak match", []string{string(weak)}, string(weak), true},
		{"strong client matches weak server", []string{strings.TrimPrefix(string(weak), "W/")}, string(weak), true},
		{"weak client matches strong server", []string{"W/" + string(strong)}, string(strong), true},
		{"wildcard", []string{"*"}, string(strong), true},
		{"comma separated list", []string{string(other) + ", " + string(strong)}, string(strong), true},
		{"multiple headers", []string{string(other), string(strong)}, string(strong), true},
		{"mismatch", []string{string(other)}, string(strong), false},
		{"empty", nil, string(strong), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ETagMatchWeak(tc.client, ETagStrong(tc.server)); got != tc.want {
				t.Errorf("ETagMatchWeak(%v, %q) = %v, want %v", tc.client, tc.server, got, tc.want)
			}
		})
	}
}

func TestErrPrecondition(t *testing.T) {
	strong := GetEtagStrongLiteral("deadbeef")
	other := GetEtagStrongLiteral("cafebabe")
	weakSame := "W/" + string(strong)

	tests := []struct {
		name   string
		client []string
		want   error
	}{
		{"nil slice", nil, ErrPreconditionRequired},
		{"empty slice", []string{}, ErrPreconditionRequired},
		{"single empty string", []string{""}, ErrPreconditionRequired},
		{"whitespace only", []string{"  \t  "}, ErrPreconditionRequired},
		{"comma only", []string{" , , "}, ErrPreconditionFailed},
		{"unclosed quote", []string{`"abc`}, ErrPreconditionFailed},
		{"weak etag rejected", []string{weakSame}, ErrPreconditionFailed},
		{"mismatched strong etag", []string{string(other)}, ErrPreconditionFailed},
		{"matching strong etag", []string{string(strong)}, nil},
		{"wildcard", []string{"*"}, nil},
		{"weak then matching strong in same header", []string{weakSame + ", " + string(strong)}, nil},
		{"weak then matching strong in separate headers", []string{weakSame, string(strong)}, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ErrPrecondition(strong, tc.client)
			if !errors.Is(err, tc.want) {
				t.Errorf("ErrPrecondition(%v) = %v, want %v", tc.client, err, tc.want)
			}
		})
	}
}
