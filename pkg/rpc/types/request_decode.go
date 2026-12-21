package rpctypes

import (
	"bytes"
	"encoding/json"
)

func ValidRequestID(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return true
	}
	id := bytes.TrimSpace(raw)
	return json.Valid(id) && (bytes.Equal(id, []byte("null")) || id[0] == '"' || id[0] == '-' || id[0] >= '0' && id[0] <= '9')
}

// DecodeRequest separates malformed JSON, invalid envelopes and unsupported
// named parameters. Raw IDs remain exact, including integers beyond float64.
func DecodeRequest(raw []byte) (*Request, *RPCError) {
	failure := func(code int, message string) *RPCError { return &RPCError{Code: code, Message: message} }
	if !json.Valid(raw) {
		return nil, failure(ErrCodeParse, "invalid JSON")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, failure(ErrCodeInvalidRequest, "request must be an object")
	}
	req := &Request{ID: fields["id"]}
	if !ValidRequestID(req.ID) {
		req.ID = nil
		return req, failure(ErrCodeInvalidRequest, "invalid request id")
	}
	if err := json.Unmarshal(fields["jsonrpc"], &req.JSONRPC); err != nil || req.JSONRPC != "2.0" {
		return req, failure(ErrCodeInvalidRequest, "invalid jsonrpc version")
	}
	if err := json.Unmarshal(fields["method"], &req.Method); err != nil || req.Method == "" {
		return req, failure(ErrCodeInvalidRequest, "method is required")
	}
	params := bytes.TrimSpace(fields["params"])
	if len(params) > 0 && !bytes.Equal(params, []byte("null")) {
		if params[0] != '[' {
			return req, failure(ErrCodeInvalidParams, "positional parameters must be an array")
		}
		if err := json.Unmarshal(params, &req.Params); err != nil {
			return req, failure(ErrCodeInvalidParams, "invalid parameters")
		}
	}
	return req, nil
}
