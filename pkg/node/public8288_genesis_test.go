package node

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPublic8288OfflineGenesis(t *testing.T) {
	path := filepath.Join("..", "research", "public8288", "genesis.json")
	template, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	block, err := Public8288GenesisBlock(path)
	if err != nil {
		t.Fatal(err)
	}
	if block.Hash().Hex() != "0x129efa49ce85590b5f37906b3e60c95167fff760c084123e79ac09b1758d5158" {
		t.Fatal("unexpected P0 block zero")
	}
	tmp := filepath.Join(t.TempDir(), "genesis.json")
	replace := func(from, to string) {
		t.Helper()
		changed := bytes.Replace(template, []byte(from), []byte(to), 1)
		if bytes.Equal(changed, template) {
			t.Fatalf("missing %q", from)
		}
		if err := os.WriteFile(tmp, changed, 0600); err != nil {
			t.Fatal(err)
		}
	}
	replace(`"alloc": {`, `"alloc": {"0x1212121212121212121212121212121212121212":{"balance":"100"},`)
	funded, err := Public8288GenesisBlock(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if funded.Hash() == block.Hash() || funded.Header().Root == block.Header().Root {
		t.Fatal("funding did not affect block zero")
	}
	for from, to := range map[string]string{
		`"ChainID": 8288002`:                   `"ChainID": 1`,
		"657468323033302d383238382d70302d7636": "1234",
		`"proofProtocol": 6`:                   `"proofProtocol": 7`,
		`"config":`:                            `"config"!`,
	} {
		replace(from, to)
		if _, err := Public8288GenesisBlock(tmp); err == nil {
			t.Errorf("accepted change to %s", to)
		}
	}
}
