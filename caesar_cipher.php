<?php
// Caesar Cipher - PHP
// Mata Kuliah: Analisis dan Desain Perangkat Lunak
// Teknik Pengkodean: Caesar Cipher (Shift Cipher)

/**
 * Mengenkripsi teks menggunakan Caesar Cipher.
 *
 * @param string $text  Teks plaintext yang akan dienkripsi
 * @param int    $shift Jumlah pergeseran karakter (kunci)
 * @return string       Teks ciphertext hasil enkripsi
 */
function encrypt(string $text, int $shift): string {
    $result = "";
    for ($i = 0; $i < strlen($text); $i++) {
        $char = $text[$i];
        if (ctype_alpha($char)) {
            $base = ctype_upper($char) ? ord('A') : ord('a');
            $result .= chr((ord($char) - $base + $shift) % 26 + $base);
        } else {
            $result .= $char;
        }
    }
    return $result;
}

/**
 * Mendekripsi teks menggunakan Caesar Cipher.
 *
 * @param string $text  Teks ciphertext yang akan didekripsi
 * @param int    $shift Jumlah pergeseran karakter (kunci)
 * @return string       Teks plaintext hasil dekripsi
 */
function decrypt(string $text, int $shift): string {
    return encrypt($text, -$shift);
}

// === DEMO ===
$plaintext = "Hello World";
$shiftKey  = 3;

$ciphertext = encrypt($plaintext, $shiftKey);
$decrypted  = decrypt($ciphertext, $shiftKey);

echo "=== Caesar Cipher (PHP) ===\n";
echo "Plaintext  : $plaintext\n";
echo "Shift Key  : $shiftKey\n";
echo "Ciphertext : $ciphertext\n";
echo "Decrypted  : $decrypted\n";
?>
