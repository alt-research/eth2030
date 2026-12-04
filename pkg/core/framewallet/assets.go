package framewallet

import (
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

//go:embed contracts/demo-assets.json
var assets []byte

// DemoContract returns the exact compiled creation/runtime for the bounded
// business fixtures. Production applications require their own reviewed pins.
func DemoContract(name string) (creation, runtime []byte, err error) {
	var artifact struct {
		Contracts map[string]struct {
			EVM struct {
				Bytecode         struct{ Object string }
				DeployedBytecode struct{ Object string }
			}
		}
	}
	if err = json.Unmarshal(assets, &artifact); err != nil {
		return
	}
	c, ok := artifact.Contracts[name]
	if !ok {
		err = fmt.Errorf("unknown demo contract %q", name)
		return
	}
	creation, err = hex.DecodeString(c.EVM.Bytecode.Object)
	if err != nil {
		return
	}
	runtime, err = hex.DecodeString(c.EVM.DeployedBytecode.Object)
	return
}
