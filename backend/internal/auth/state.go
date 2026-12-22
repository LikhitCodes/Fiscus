package auth

import(
	"crypto/rand"
	"encoding/base64"
)

//create a state to prevent csrf
func GenerateState() (string, error) {
    b := make([]byte, 32)

    _, err := rand.Read(b)
    if err != nil {
        return "", err
    }

    return base64.RawURLEncoding.EncodeToString(b), nil
}