package toolruntime

import "testing"

func TestGetOptionalObjectFromJSONString(t *testing.T) {
	value, ok, err := GetOptionalObject(map[string]any{
		"payload": `{"key":"value"}`,
	}, "payload")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected value to be present")
	}
	if value["key"] != "value" {
		t.Fatalf("unexpected payload: %#v", value)
	}
}

func TestGetOptionalStringSliceFromCommaSeparated(t *testing.T) {
	values, ok, err := GetOptionalStringSlice(map[string]any{
		"tags": "a, b, c",
	}, "tags")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected value to be present")
	}
	if len(values) != 3 || values[0] != "a" || values[2] != "c" {
		t.Fatalf("unexpected values: %#v", values)
	}
}

func TestGetOptionalFloatFromString(t *testing.T) {
	value, ok, err := GetOptionalFloat(map[string]any{
		"ratio": "1.5",
	}, "ratio")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected value to be present")
	}
	if value != 1.5 {
		t.Fatalf("unexpected value: %v", value)
	}
}
