package random

import (
	"crypto/rand"
	"encoding/binary"
)

func GetSecureRandom() (uint64, error) {
	var b [8]byte
	
	_, err := rand.Read(b[:])
	if err != nil {
		return 0, err
	}

	return binary.LittleEndian.Uint64(b[:]), nil
}

func NewRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	
	b := make([]byte, length)
	for i := range b {
		num, err := GetSecureRandom()
		if err != nil {
			panic("failed to generate secure random number: " + err.Error())
		}
		
		b[i] = charset[num%uint64(len(charset))]
	}
	
	return string(b)
}