package envelope

// Object: what is stored; the data key is only there in encrypted form.
type Object struct {
	KeyID      string
	WrappedKey []byte
	Ciphertext []byte
}

// Encrypt encrypts an object with a fresh data key.
func (k *KMS) Encrypt(keyID string, plain []byte) (Object, error) {
	master, ok := k.keys[keyID]
	if !ok {
		return Object{}, ErrUnknownKey
	}
	dk := make([]byte, 32) // ① one data key per object
	if _, err := randRead(dk); err != nil {
		return Object{}, err
	}
	ct, err := seal(dk, plain)
	if err != nil {
		return Object{}, err
	}
	wk, err := seal(master, dk) // ② only the data key is wrapped
	return Object{keyID, wk, ct}, err
}

func (k *KMS) Decrypt(o Object) ([]byte, error) {
	master, ok := k.keys[o.KeyID]
	if !ok {
		return nil, ErrUnknownKey
	}
	dk, err := open(master, o.WrappedKey)
	if err != nil {
		return nil, err
	}
	return open(dk, o.Ciphertext)
}

// Rewrap changes master key without touching the data.
func (k *KMS) Rewrap(o Object, newID string) (Object, error) {
	dk, err := open(k.keys[o.KeyID], o.WrappedKey)
	if err != nil {
		return Object{}, err
	}
	wk, err := seal(k.keys[newID], dk) // ③ a few bytes, not 2 GB
	return Object{newID, wk, o.Ciphertext}, err
}
