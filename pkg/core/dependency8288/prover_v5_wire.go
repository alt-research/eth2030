package dependency8288

import "bytes"

type proverBytes32 struct {
	value   [32]byte
	present bool
}

// Fixed arrays in encoding/json otherwise pad short inputs and truncate long
// ones. The v5 public contract requires exactly thirty-two byte integers.
func (v *proverBytes32) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '[' || raw[len(raw)-1] != ']' {
		return ErrUnavailable
	}
	position, count := 1, 0
	space := func() {
		for position < len(raw)-1 && (raw[position] == ' ' || raw[position] == '\n' || raw[position] == '\r' || raw[position] == '\t') {
			position++
		}
	}
	for {
		space()
		if position >= len(raw)-1 || count >= 32 {
			return ErrUnavailable
		}
		start, value := position, 0
		for position < len(raw)-1 && raw[position] >= '0' && raw[position] <= '9' {
			value = value*10 + int(raw[position]-'0')
			position++
			if position-start > 3 || value > 255 {
				return ErrUnavailable
			}
		}
		if position == start || position-start > 1 && raw[start] == '0' {
			return ErrUnavailable
		}
		v.value[count] = byte(value)
		count++
		space()
		if position == len(raw)-1 {
			break
		}
		if raw[position] != ',' {
			return ErrUnavailable
		}
		position++
	}
	if count != 32 {
		return ErrUnavailable
	}
	v.present = true
	return nil
}

func (out *remoteJobV5) UnmarshalJSON(raw []byte) error {
	type plain remoteJobV5
	var wire struct {
		*plain
		VerifyingKey proverBytes32
		Claims       []struct{ Key, Message proverBytes32 }
	}
	wire.plain = (*plain)(out)
	if err := strictJSON(raw, &wire); err != nil {
		return err
	}
	if out.Status == "proved" && !wire.VerifyingKey.present {
		return ErrUnavailable
	}
	out.VerifyingKey = wire.VerifyingKey.value
	out.Claims = make([]Claim, len(wire.Claims))
	for i, claim := range wire.Claims {
		if !claim.Key.present || !claim.Message.present {
			return ErrUnavailable
		}
		out.Claims[i] = Claim{Key: claim.Key.value, Message: claim.Message.value}
	}
	return nil
}
