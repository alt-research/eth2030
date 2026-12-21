package dependency8288

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

func strictJSON(raw []byte, out any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	var trailing any
	if d.Decode(&trailing) != io.EOF {
		return errors.New("trailing aggregation JSON")
	}
	return nil
}
func readProverRequest(reader io.Reader) (request, error) {
	var input request
	raw, err := io.ReadAll(io.LimitReader(reader, MaxRequestBytes+1))
	if err != nil || len(raw) > MaxRequestBytes {
		return input, errors.New("aggregation request byte budget")
	}
	if err = strictJSON(raw, &input); err != nil {
		return input, err
	}
	if input.Version != ProtocolVersion || input.Action != "prove" || len(input.Proof) != 0 || len(input.Claims) != 0 || input.DepsHash != nil || input.VerifyingKey != nil || input.XMSS != nil ||
		len(input.Children) > 16 || len(input.Signatures) > 256 || len(input.Children)+len(input.Signatures) == 0 || (input.Keep != nil && (len(*input.Keep) == 0 || len(*input.Keep) > MaxClaims)) {
		return input, errors.New("aggregation accepts bounded public proving jobs only")
	}
	return input, nil
}
