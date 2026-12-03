//go:build !leanvm || !cgo || !((linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package leanvm

func New(int) (*Backend, error) { return nil, ErrUnavailable }
func (*Backend) SignFixture([32]byte, [32]byte) (SignedMessage, error) {
	return SignedMessage{}, ErrUnavailable
}
func (*Backend) VerifySignature(SignedMessage) error { return ErrUnavailable }
func (*Backend) Verify([]byte, []Claim) error        { return ErrUnavailable }
func (*Backend) Prove([]Artifact, []SignedMessage, []Claim) (Artifact, error) {
	return Artifact{}, ErrUnavailable
}
