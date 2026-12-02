package main

import "testing"

// TestComputeHashKnownValues сверяет вычисленные хэши с известными значениями.
func TestComputeHashKnownValues(t *testing.T) {
	cases := []struct {
		algo string
		text string
		want string
	}{
		{"md5", "hello", "5d41402abc4b2a76b9719d911017c592"},
		{"sha256", "hello", "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"},
		{"sha512", "hello", "9b71d224bd62f3785d96d46ad3ea3d73319bfbc2890caadae2dff72519673ca72323c3d99ba5c11d7c7acc6e14b8c5da0c4663475c2e5c3adef46f73bcdec043"},
		{"sha256", "", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"sha256", "привет", "e58f1e8c55fa105bdd3f40e5037eb0b039b5998d52c05e6cd98878dd2da5cab2"},
	}
	for _, c := range cases {
		got, err := computeHash(c.algo, c.text)
		if err != nil || got != c.want {
			t.Errorf("%s(%q) = %q, %v; ожидалось %q", c.algo, c.text, got, err, c.want)
		}
	}
}

// TestComputeHashUnknownAlgorithm проверяет обработку неизвестного алгоритма.
func TestComputeHashUnknownAlgorithm(t *testing.T) {
	if _, err := computeHash("crc32", "hello"); err == nil {
		t.Error("ожидалась ошибка для неизвестного алгоритма")
	}
}

// TestVerifyHash проверяет подтверждение и нарушение целостности.
func TestVerifyHash(t *testing.T) {
	good := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

	if ok, err := verifyHash("sha256", "hello", good); !ok || err != nil {
		t.Errorf("совпадающий хэш: %v, %v", ok, err)
	}
	if ok, _ := verifyHash("sha256", "hello!", good); ok {
		t.Error("изменённая строка не должна совпасть с хэшем")
	}
	if ok, _ := verifyHash("sha256", "hello", good[:63]+"0"); ok {
		t.Error("изменённый хэш не должен совпасть")
	}
	if ok, _ := verifyHash("sha256", "hello", "  "+good+"\n"); !ok {
		t.Error("пробелы по краям хэша должны игнорироваться")
	}
	if ok, _ := verifyHash("sha256", "hello", "2CF24DBA5FB0A30E26E83B2AC5B9E29E1B161E5C1FA7425E73043362938B9824"); !ok {
		t.Error("регистр букв в хэше не должен влиять")
	}
}
