package main_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoot(t *testing.T) {
	t.Run("correct - os.root won't allow access to files outside the container path", func(t *testing.T) {
		root, err := os.OpenRoot("./path/config")
		if err != nil {
			t.Fatalf("Expected nil, got %v", err)
		}

		b, err := root.ReadFile(".env")
		if err != nil {
			t.Fatalf("Expected nil, got %v", err)
		}

		expected := "API_PRIVATE_PEY=XYZ123\nACCOUNT_ID=JSMITH123\nDATABASE_URL=db:admin:password@host:port/db_name\n"
		if string(b) != expected {
			t.Errorf("Expected %q, got %q", expected, string(b))
		}

		// root will return an error when trying to find a file out of the container path
		_, err = root.ReadFile("../security/bank_accounts.json")
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})

	t.Run("incorrect - file out of the container path could be found using os", func(t *testing.T) {
		currentDir, _ := os.Getwd()
		os.Chdir(filepath.Join(currentDir, "/path/config"))

		// os won't return an error when trying to find a file out of the container path.
		_, err := os.ReadFile("../security/bank_accounts.json")
		if err != nil {
			t.Fatal(err)
		}
	})
}
