package envelope

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"testing"
)

// Corrigé de l'exercice de la fiche P087. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Le contexte est authentifié, pas chiffré : il entre dans les données additionnelles d'AES-GCM.
func sealFor(key, plain []byte, order string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	randRead(nonce)
	return gcm.Seal(nonce, nonce, plain, []byte("order="+order)), nil
}

func openFor(key, sealed []byte, order string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil || len(sealed) < gcm.NonceSize() {
		return nil, errors.New("envelope: illisible")
	}
	n := gcm.NonceSize()
	return gcm.Open(nil, sealed[:n], sealed[n:], []byte("order="+order))
}

func TestCiphertextIsTiedToItsOrder(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	sealed, err := sealFor(key, []byte("row F, seat 12"), "ord-81")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := openFor(key, sealed, "ord-81"); err != nil || string(got) != "row F, seat 12" {
		t.Fatal(string(got), err)
	}
	if _, err := openFor(key, sealed, "ord-82"); err == nil {
		t.Fatal("un billet recopié sur une autre commande doit être refusé")
	}
}
