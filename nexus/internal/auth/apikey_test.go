package auth

import "testing"

func TestHashKey_Deterministic(t *testing.T) {
	plaintext := "nx_test_key_12345"
	hash1 := HashKey(plaintext)
	hash2 := HashKey(plaintext)

	if hash1 != hash2 {
		t.Errorf("HashKey should be deterministic: got %q and %q for same input", hash1, hash2)
	}
}

func TestHashKey_DifferentInputsDifferentHashes(t *testing.T) {
	hash1 := HashKey("nx_key_one")
	hash2 := HashKey("nx_key_two")

	if hash1 == hash2 {
		t.Error("different plaintext keys produced the same hash")
	}
}

func TestGenerateAPIKey_ProducesUsablePair(t *testing.T) {
	plaintext, hash, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey failed: %v", err)
	}

	if plaintext == "" || hash == "" {
		t.Fatal("expected non-empty plaintext and hash")
	}

	// The hash returned must match what HashKey independently computes
	// for the same plaintext — this is the property Verify() relies on.
	if HashKey(plaintext) != hash {
		t.Error("hash returned by GenerateAPIKey does not match HashKey(plaintext)")
	}
}