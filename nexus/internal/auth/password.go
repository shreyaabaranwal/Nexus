package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword uses bcrypt (not SHA-256 like HashKey in apikey.go) —
// deliberately different from API key hashing. Passwords are
// low-entropy and human-chosen, so they need a slow, salted hash that
// resists brute-force/rainbow-table attacks. API keys are already
// high-entropy random strings (see GenerateAPIKey), so a fast
// deterministic hash is correct there — using bcrypt for API keys
// would just slow down every authenticated request for no security
// benefit, and using SHA-256 for passwords would make them
// crackable at scale.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword returns true if the plaintext password matches the
// stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}