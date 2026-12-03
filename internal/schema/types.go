package schema

import (
	"bytes"
	"encoding/json"
)

type Type string

const (
	Object  Type = "object"
	Array   Type = "array"
	String  Type = "string"
	Number  Type = "number"
	Boolean Type = "boolean"
	Null    Type = "null"
	Invalid Type = "invalid"
	//json schema only
	Integer Type = "integer"
)

func JsonType(raw json.RawMessage) Type {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return Invalid
	}

	switch trimmed[0] {
	case '{':
		return Object
	case '[':
		return Array
	case '"':
		return String
	case 't', 'f':
		return Boolean
	case 'n':
		return Null
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if bytes.ContainsAny(trimmed, ".eE") {
			return Number
		}
		return Integer
	default:
		return Invalid
	}
}

type Format string

const (
	FormatInt32        Format = "int32"
	FormatInt64        Format = "int64"
	FormatFloat        Format = "float"
	FormatDouble       Format = "double"
	FormatDateTime     Format = "date-time"
	FormatURI          Format = "uri"
	FormatURIReference Format = "uri-reference"
)
