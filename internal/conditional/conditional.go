package conditional

import (
	"crypto/sha256"
	"customcomplete/internal/httparts"
	"encoding/gob"
	"errors"
	"fmt"
	"strings"
)

type ETagWeak string

type ETagStrong string

func ETag[T ETagWeak | ETagStrong](etag T) string {
	return string(etag)
}

func GetEtagWeak(output []byte) ETagWeak {
	hash := sha256.Sum256(output)
	return ETagWeak(fmt.Sprintf(`W/"%x"`, hash[:16]))
}

// generates a 66 bytes long Strong ETag (sha-256: 32 bytes =%x=> 64 bytes + 2x" => 66 bytes )
func GetEtagStrong(v any) (ETagStrong, error) {
	hash := sha256.New()
	enc := gob.NewEncoder(hash)
	if err := enc.Encode(v); err != nil {
		return "", fmt.Errorf("failed to encode v(%v) for ETag: %w", v, err)
	}
	sum := hash.Sum(nil)

	return ETagStrong(fmt.Sprintf(`"%x"`, sum)), nil
}

func GetEtagStrongBytes(b []byte) ETagStrong {
	return ETagStrong(fmt.Sprintf(`"%x"`, sha256.Sum256(b)))
}

func GetEtagStrongLiteral(str string) ETagStrong {
	return ETagStrong(`"` + str + `"`)
}

func normalizeETag(etag string) string {
	return strings.Trim(strings.TrimPrefix(strings.TrimSpace(etag), "W/"), `"`)
}

func ETagMatchWeak[T ETagWeak | ETagStrong](clientEtags []string, etag T) bool {
	serverEtagNorm := normalizeETag(string(etag))

	for _, header := range clientEtags {
		for _, val := range httparts.SplitList(header, ',') {
			if strings.TrimSpace(val) == "*" {
				return true
			}

			if normalizeETag(val) == serverEtagNorm {
				return true
			}
		}
	}
	return false
}

var (
	ErrPreconditionRequired = errors.New("The server requires the request to be conditional")
	ErrPreconditionFailed   = errors.New("The server's representation doesn't match any of those provided")
)

func ErrPrecondition(etagStrong ETagStrong, etagsClient []string) error {
	serverEtagNorm := normalizeETag(string(etagStrong))
	hasValue := false

	for _, header := range etagsClient {
		if strings.TrimSpace(header) == "" {
			continue
		}
		hasValue = true
		for _, rawVal := range httparts.SplitList(header, ',') {
			val := strings.TrimSpace(rawVal)
			if val == "" {
				continue
			}
			if val == "*" {
				return nil
			}
			if strings.HasPrefix(val, "W/") {
				continue
			}
			if normalizeETag(val) == serverEtagNorm {
				return nil
			}
		}
	}

	if !hasValue {
		return ErrPreconditionRequired
	}
	return ErrPreconditionFailed
}
