package utils

import "strconv"

// ValidateLuhn vérifie un numéro de carte avec l'algorithme de Luhn
func ValidateLuhn(cardNumber string) bool {
	// Retirer les espaces si présents
	var digits string
	for _, char := range cardNumber {
		if char >= '0' && char <= '9' {
			digits += string(char)
		}
	}

	// Vérifier la longueur (généralement entre 13 et 19)
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}

	sum := 0
	alternate := false

	// Parcourir de droite à gauche
	for i := len(digits) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(digits[i]))
		if err != nil {
			return false
		}

		if alternate {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// GetLastDigits retourne les 4 derniers chiffres d'une carte
func GetLastDigits(cardNumber string) string {
	// Retirer les espaces
	var digits string
	for _, char := range cardNumber {
		if char >= '0' && char <= '9' {
			digits += string(char)
		}
	}

	if len(digits) < 4 {
		return digits
	}

	return digits[len(digits)-4:]
}
