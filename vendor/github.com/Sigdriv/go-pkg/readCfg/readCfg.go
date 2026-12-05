package readcfg

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/sirupsen/logrus"
)

// ResolveFileReferences recursively iterates through all fields in the config
// and replaces string values starting with "file::" with the content of the file.
// It returns an error if config is not a pointer.
func ResolveFileReferences(config interface{}) error {
	v := reflect.ValueOf(config)

	// Enforce pointer to ensure fields are addressable and can be modified
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("config must be a non-nil pointer")
	}

	resolveFileReferencesRecursive(v)
	return nil
}

func resolveFileReferencesRecursive(v reflect.Value) {
	// Handle pointers
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}

	// Handle slices (iterate through each element)
	if v.Kind() == reflect.Slice {
		for i := 0; i < v.Len(); i++ {
			resolveFileReferencesRecursive(v.Index(i))
		}
		return
	}

	// Only process structs from here on
	if v.Kind() != reflect.Struct {
		return
	}

	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// Skip unexported fields
		if !field.CanSet() {
			continue
		}

		switch field.Kind() {
		case reflect.String:
			value := field.String()
			if strings.HasPrefix(value, "file::") {
				// Extract path and clean up any leading "./"
				filePath := strings.TrimPrefix(value, "file::")
				filePath = strings.TrimPrefix(filePath, "./")

				// Safely construct the path relative to ./cfg/
				correctPath := filepath.Join(".", "cfg", filePath)

				fileData, err := os.ReadFile(correctPath)
				if err != nil {
					logrus.Fatalf("Failed to read file for field %s: %v", fieldType.Name, err)
				}

				// Trim whitespace/newlines from file content
				field.SetString(strings.TrimSpace(string(fileData)))
				logrus.Infof("Loaded %s from file: %s", fieldType.Name, correctPath)
			}

		case reflect.Struct, reflect.Ptr, reflect.Slice:
			// Recursively process nested structs, pointers, and slices
			resolveFileReferencesRecursive(field)
		}
	}
}
