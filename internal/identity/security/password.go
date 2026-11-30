package security

import "golang.org/x/crypto/bcrypt"

// HashPassword crea un hash bcrypt con salt casuale incluso nell'hash restituito.
// Il testo originale non va mai salvato nel database.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword confronta la password ricevuta con l'hash memorizzato.
func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
