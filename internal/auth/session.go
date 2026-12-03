package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Identity struct{ UserID, CircuitID string }

func Sign(secret, userID, circuitID string, ttl time.Duration) string {
	payload := fmt.Sprintf("%s|%s|%d", userID, circuitID, time.Now().Add(ttl).Unix())
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." +
		base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func Verify(secret, token string) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Identity{}, errors.New("token malformado")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Identity{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Identity{}, err
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return Identity{}, errors.New("firma inválida")
	}
	f := strings.Split(string(payload), "|")
	if len(f) != 3 {
		return Identity{}, errors.New("payload inválido")
	}
	exp, err := strconv.ParseInt(f[2], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return Identity{}, errors.New("sesión expirada")
	}
	return Identity{UserID: f[0], CircuitID: f[1]}, nil
}
