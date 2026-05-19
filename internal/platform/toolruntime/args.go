package toolruntime

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func GetRequiredString(args map[string]any, keys ...string) (string, error) {
	value, ok, err := GetOptionalString(args, keys...)
	if err != nil {
		return "", err
	}
	if ok && strings.TrimSpace(value) != "" {
		return value, nil
	}
	if len(keys) == 0 {
		return "", fmt.Errorf("required argument is missing")
	}
	return "", fmt.Errorf("%s is required", keys[0])
}

func GetOptionalString(args map[string]any, keys ...string) (string, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}
		switch typed := value.(type) {
		case nil:
			return "", true, nil
		case string:
			return strings.TrimSpace(typed), true, nil
		default:
			return "", true, fmt.Errorf("%s must be a string", key)
		}
	}
	return "", false, nil
}

func GetOptionalBool(args map[string]any, keys ...string) (bool, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}

		switch typed := value.(type) {
		case nil:
			return false, true, nil
		case bool:
			return typed, true, nil
		case string:
			trimmed := strings.ToLower(strings.TrimSpace(typed))
			switch trimmed {
			case "":
				return false, true, nil
			case "1", "true", "yes":
				return true, true, nil
			case "0", "false", "no":
				return false, true, nil
			default:
				return false, true, fmt.Errorf("%s must be a boolean", key)
			}
		default:
			return false, true, fmt.Errorf("%s must be a boolean", key)
		}
	}
	return false, false, nil
}

func GetOptionalInt(args map[string]any, keys ...string) (int, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}
		switch typed := value.(type) {
		case nil:
			return 0, true, nil
		case int:
			return typed, true, nil
		case int32:
			return int(typed), true, nil
		case int64:
			return int(typed), true, nil
		case float64:
			if math.Trunc(typed) != typed {
				return 0, true, fmt.Errorf("%s must be an integer", key)
			}
			return int(typed), true, nil
		case string:
			trimmed := strings.TrimSpace(typed)
			if trimmed == "" {
				return 0, true, nil
			}
			parsed, err := strconv.Atoi(trimmed)
			if err != nil {
				return 0, true, fmt.Errorf("%s must be an integer", key)
			}
			return parsed, true, nil
		default:
			return 0, true, fmt.Errorf("%s must be an integer", key)
		}
	}
	return 0, false, nil
}

func GetOptionalFloat(args map[string]any, keys ...string) (float64, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}
		switch typed := value.(type) {
		case nil:
			return 0, true, nil
		case float64:
			return typed, true, nil
		case float32:
			return float64(typed), true, nil
		case int:
			return float64(typed), true, nil
		case int32:
			return float64(typed), true, nil
		case int64:
			return float64(typed), true, nil
		case string:
			trimmed := strings.TrimSpace(typed)
			if trimmed == "" {
				return 0, true, nil
			}
			parsed, err := strconv.ParseFloat(trimmed, 64)
			if err != nil {
				return 0, true, fmt.Errorf("%s must be a number", key)
			}
			return parsed, true, nil
		default:
			return 0, true, fmt.Errorf("%s must be a number", key)
		}
	}
	return 0, false, nil
}

func GetOptionalStringSlice(args map[string]any, keys ...string) ([]string, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}
		switch typed := value.(type) {
		case nil:
			return nil, true, nil
		case string:
			return splitCommaDelimitedStrings(typed), true, nil
		case []string:
			return normalizeStringSlice(typed), true, nil
		case []any:
			items := make([]string, 0, len(typed))
			for _, item := range typed {
				text, ok := item.(string)
				if !ok {
					return nil, true, fmt.Errorf("%s must contain only strings", key)
				}
				items = append(items, text)
			}
			return normalizeStringSlice(items), true, nil
		default:
			return nil, true, fmt.Errorf("%s must be a string or array of strings", key)
		}
	}
	return nil, false, nil
}

func GetOptionalObject(args map[string]any, keys ...string) (map[string]any, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}
		switch typed := value.(type) {
		case nil:
			return nil, true, nil
		case map[string]any:
			return typed, true, nil
		case string:
			trimmed := strings.TrimSpace(typed)
			if trimmed == "" {
				return nil, true, nil
			}
			parsed := map[string]any{}
			if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
				return nil, true, fmt.Errorf("%s must be an object", key)
			}
			return parsed, true, nil
		default:
			return nil, true, fmt.Errorf("%s must be an object", key)
		}
	}
	return nil, false, nil
}

func GetOptionalObjectSlice(args map[string]any, keys ...string) ([]map[string]any, bool, error) {
	for _, key := range keys {
		value, exists := args[key]
		if !exists {
			continue
		}
		switch typed := value.(type) {
		case nil:
			return nil, true, nil
		case []map[string]any:
			return typed, true, nil
		case []any:
			items := make([]map[string]any, 0, len(typed))
			for _, item := range typed {
				row, ok := item.(map[string]any)
				if !ok {
					return nil, true, fmt.Errorf("%s must contain only objects", key)
				}
				items = append(items, row)
			}
			return items, true, nil
		case string:
			trimmed := strings.TrimSpace(typed)
			if trimmed == "" {
				return nil, true, nil
			}
			parsed := []map[string]any{}
			if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
				return nil, true, fmt.Errorf("%s must be an array of objects", key)
			}
			return parsed, true, nil
		default:
			return nil, true, fmt.Errorf("%s must be an array of objects", key)
		}
	}
	return nil, false, nil
}

func splitCommaDelimitedStrings(value string) []string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		items = append(items, part)
	}
	return normalizeStringSlice(items)
}

func normalizeStringSlice(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	output := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		output = append(output, trimmed)
	}
	if len(output) == 0 {
		return nil
	}
	return output
}
