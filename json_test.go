package main_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"
	"time"
)

func TestJsonV2(t *testing.T) {
	user := struct {
		Name     string    `json:"name"`
		Email    string    `json:"email"`
		Age      int       `json:"age"`
		Birthday time.Time `json:"birthday,format:'2006-01-02'"`
		Active   bool      `json:"active"`
	}{
		Name:     "John Smith",
		Email:    "jsmith@example.com",
		Age:      30,
		Birthday: time.Date(2025, time.September, 19, 0, 0, 0, 0, time.UTC),
		Active:   false,
	}

	boolMarshaler := json.MarshalToFunc(func(enc *jsontext.Encoder, v bool) error {
		if v {
			return enc.WriteToken(jsontext.String("Yes"))
		}

		return enc.WriteToken(jsontext.String("No"))
	})

	b, err := json.Marshal(&user, json.WithMarshalers(boolMarshaler))
	if err != nil {
		t.Errorf("Expected nil, got error: %v", err)
	}

	expected := `{"name":"John Smith","email":"jsmith@example.com","age":30,"birthday":"2025-09-19T00:00:00Z","active":"No"}`
	if output := string(b); output != expected {
		t.Errorf("\nexpected:\n\t%q\ngot:\n\t%q", expected, output)
	}
}
