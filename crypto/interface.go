package crypto

type Encryption interface {
	Encrypt(plaintext []byte) (string, error)
}

type Dencryption interface {
	Decrypt(ciphertext string) (string, error)
}
