# Caesar Cipher - Python
# Mata Kuliah: Analisis dan Desain Perangkat Lunak
# Teknik Pengkodean: Caesar Cipher (Shift Cipher)

def encrypt(text: str, shift: int) -> str:
    """
    Mengenkripsi teks menggunakan Caesar Cipher.
    
    Args:
        text  : Teks plaintext yang akan dienkripsi
        shift : Jumlah pergeseran karakter (kunci)
    
    Returns:
        Teks ciphertext hasil enkripsi
    """
    result = ""
    for char in text:
        if char.isalpha():
            base = ord('A') if char.isupper() else ord('a')
            result += chr((ord(char) - base + shift) % 26 + base)
        else:
            result += char
    return result


def decrypt(text: str, shift: int) -> str:
    """
    Mendekripsi teks menggunakan Caesar Cipher.
    
    Args:
        text  : Teks ciphertext yang akan didekripsi
        shift : Jumlah pergeseran karakter (kunci)
    
    Returns:
        Teks plaintext hasil dekripsi
    """
    return encrypt(text, -shift)


# === DEMO ===
if __name__ == "__main__":
    plaintext = "Hello World"
    shift_key  = 3

    ciphertext = encrypt(plaintext, shift_key)
    decrypted  = decrypt(ciphertext, shift_key)

    print("=== Caesar Cipher (Python) ===")
    print(f"Plaintext  : {plaintext}")
    print(f"Shift Key  : {shift_key}")
    print(f"Ciphertext : {ciphertext}")
    print(f"Decrypted  : {decrypted}")
