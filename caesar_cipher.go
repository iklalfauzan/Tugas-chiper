// Caesar Cipher - Go
// Mata Kuliah: Analisis dan Desain Perangkat Lunak
// Teknik Pengkodean: Caesar Cipher (Shift Cipher)

package main

import "fmt"

// Encrypt mengenkripsi teks menggunakan Caesar Cipher.
//
// Parameters:
//
//	text  - Teks plaintext yang akan dienkripsi
//	shift - Jumlah pergeseran karakter (kunci)
//
// Returns:
//
//	Teks ciphertext hasil enkripsi
func Encrypt(text string, shift int) string {
	result := []rune{}
	shift = ((shift % 26) + 26) % 26 // normalisasi negatif

	for _, char := range text {
		if char >= 'A' && char <= 'Z' {
			result = append(result, rune((int(char-'A')+shift)%26)+('A'))
		} else if char >= 'a' && char <= 'z' {
			result = append(result, rune((int(char-'a')+shift)%26)+('a'))
		} else {
			result = append(result, char)
		}
	}
	return string(result)
}

// Decrypt mendekripsi teks menggunakan Caesar Cipher.
//
// Parameters:
//
//	text  - Teks ciphertext yang akan didekripsi
//	shift - Jumlah pergeseran karakter (kunci)
//
// Returns:
//
//	Teks plaintext hasil dekripsi
func Decrypt(text string, shift int) string {
	return Encrypt(text, -shift)
}

// === DEMO ===
func main() {
	plaintext := "Hello World"
	shiftKey  := 3

	ciphertext := Encrypt(plaintext, shiftKey)
	decrypted  := Decrypt(ciphertext, shiftKey)

	fmt.Println("=== Caesar Cipher (Go) ===")
	fmt.Printf("Plaintext  : %s\n", plaintext)
	fmt.Printf("Shift Key  : %d\n", shiftKey)
	fmt.Printf("Ciphertext : %s\n", ciphertext)
	fmt.Printf("Decrypted  : %s\n", decrypted)
}
