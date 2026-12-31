package envelope

// Object : ce qui est stocké ; la clé de données n'y est que chiffrée.
type Object struct {
	KeyID      string
	WrappedKey []byte
	Ciphertext []byte
}

// Encrypt chiffre un objet avec une clé de données neuve.
func (k *KMS) Encrypt(keyID string, plain []byte) (Object, error) {
	master, ok := k.keys[keyID]
	if !ok {
		return Object{}, ErrUnknownKey
	}
	dk := make([]byte, 32) // ① une clé de données par objet
	if _, err := randRead(dk); err != nil {
		return Object{}, err
	}
	ct, err := seal(dk, plain)
	if err != nil {
		return Object{}, err
	}
	wk, err := seal(master, dk) // ② seule la clé de données est enveloppée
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

// Rewrap change de clé maîtresse sans toucher aux données.
func (k *KMS) Rewrap(o Object, newID string) (Object, error) {
	dk, err := open(k.keys[o.KeyID], o.WrappedKey)
	if err != nil {
		return Object{}, err
	}
	wk, err := seal(k.keys[newID], dk) // ③ quelques octets, pas 2 Go
	return Object{newID, wk, o.Ciphertext}, err
}
