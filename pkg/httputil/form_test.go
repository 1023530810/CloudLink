package httputil

import (
	"testing"
)

type testFormStruct struct {
	Name    string `form:"name"`
	Age     int    `form:"age"`
	Email   string `form:"email,omitempty"`
	Ignored string `form:"-"`
	NoTag   string
}

func TestEncodeFormStruct(t *testing.T) {
	data := testFormStruct{
		Name:    "test",
		Age:     25,
		Email:   "test@example.com",
		Ignored: "should-be-ignored",
		NoTag:   "no-tag",
	}

	result, err := EncodeForm(data)
	if err != nil {
		t.Fatalf("EncodeForm failed: %v", err)
	}

	if result == "" {
		t.Fatal("Expected non-empty result")
	}

	decoded, err := DecodeForm(result)
	if err != nil {
		t.Fatalf("DecodeForm failed: %v", err)
	}

	if decoded["name"] != "test" {
		t.Fatalf("Expected name 'test', got %q", decoded["name"])
	}
	if decoded["age"] != "25" {
		t.Fatalf("Expected age '25', got %q", decoded["age"])
	}
	if decoded["email"] != "test@example.com" {
		t.Fatalf("Expected email, got %q", decoded["email"])
	}
}

func TestEncodeFormOmitEmpty(t *testing.T) {
	data := testFormStruct{
		Name: "test",
		Age:  0,
		// Email is empty, should be omitted
	}

	result, err := EncodeForm(data)
	if err != nil {
		t.Fatalf("EncodeForm failed: %v", err)
	}

	decoded, err := DecodeForm(result)
	if err != nil {
		t.Fatalf("DecodeForm failed: %v", err)
	}

	if _, ok := decoded["email"]; ok {
		t.Fatal("Expected email to be omitted")
	}
}

func TestEncodeFormPointer(t *testing.T) {
	data := &testFormStruct{Name: "ptr-test", Age: 30}
	result, err := EncodeForm(data)
	if err != nil {
		t.Fatalf("EncodeForm with pointer failed: %v", err)
	}

	decoded, err := DecodeForm(result)
	if err != nil {
		t.Fatalf("DecodeForm failed: %v", err)
	}
	if decoded["name"] != "ptr-test" {
		t.Fatalf("Expected name 'ptr-test', got %q", decoded["name"])
	}
}

func TestEncodeFormNonStruct(t *testing.T) {
	result, err := EncodeForm("not a struct")
	if err != nil {
		t.Fatalf("EncodeForm non-struct should not error: %v", err)
	}
	if result != "" {
		t.Fatalf("Expected empty result for non-struct, got %q", result)
	}
}

func TestEncodeFormMap(t *testing.T) {
	data := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
		"key3": true,
		"key4": nil,
		"key5": 3.14,
	}

	result := EncodeFormMap(data)
	if result == "" {
		t.Fatal("Expected non-empty result")
	}

	decoded, err := DecodeForm(result)
	if err != nil {
		t.Fatalf("DecodeForm failed: %v", err)
	}

	if decoded["key1"] != "value1" {
		t.Fatalf("Expected key1 'value1', got %q", decoded["key1"])
	}
	if decoded["key2"] != "42" {
		t.Fatalf("Expected key2 '42', got %q", decoded["key2"])
	}
	if decoded["key3"] != "true" {
		t.Fatalf("Expected key3 'true', got %q", decoded["key3"])
	}
}

func TestEncodeFormMapEmpty(t *testing.T) {
	result := EncodeFormMap(map[string]interface{}{})
	if result != "" {
		t.Fatalf("Expected empty result, got %q", result)
	}
}

func TestDecodeForm(t *testing.T) {
	result, err := DecodeForm("name=test&age=25&flag=true")
	if err != nil {
		t.Fatalf("DecodeForm failed: %v", err)
	}

	if result["name"] != "test" {
		t.Fatalf("Expected name 'test', got %q", result["name"])
	}
	if result["age"] != "25" {
		t.Fatalf("Expected age '25', got %q", result["age"])
	}
}

func TestDecodeFormEmpty(t *testing.T) {
	result, err := DecodeForm("")
	if err != nil {
		t.Fatalf("DecodeForm empty should not error: %v", err)
	}
	if len(result) != 0 {
		t.Fatalf("Expected empty map, got %d items", len(result))
	}
}

type testFormTypes struct {
	Str   string  `form:"str"`
	Int   int     `form:"int"`
	Uint  uint    `form:"uint"`
	Float float64 `form:"float"`
	Bool  bool    `form:"bool"`
}

func TestEncodeFormAllTypes(t *testing.T) {
	data := testFormTypes{
		Str:   "hello",
		Int:   -42,
		Uint:  100,
		Float: 3.14,
		Bool:  true,
	}

	result, err := EncodeForm(data)
	if err != nil {
		t.Fatalf("EncodeForm failed: %v", err)
	}

	decoded, err := DecodeForm(result)
	if err != nil {
		t.Fatalf("DecodeForm failed: %v", err)
	}

	if decoded["str"] != "hello" {
		t.Fatalf("Expected str 'hello', got %q", decoded["str"])
	}
	if decoded["int"] != "-42" {
		t.Fatalf("Expected int '-42', got %q", decoded["int"])
	}
	if decoded["uint"] != "100" {
		t.Fatalf("Expected uint '100', got %q", decoded["uint"])
	}
	if decoded["bool"] != "true" {
		t.Fatalf("Expected bool 'true', got %q", decoded["bool"])
	}
}
