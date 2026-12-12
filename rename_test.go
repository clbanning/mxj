package mxj

import (
	"fmt"
	"testing"
)

func TestRenameKey(t *testing.T) {
	fmt.Println("------------ rename_test.go")
	m := map[string]interface{}{
		"Div": map[string]interface{}{
			"Colour": "blue",
			"Width":  "100%",
		},
	}
	mv := Map(m)
	err := mv.RenameKey("Div.Colour", "Color")
	if err != nil {
		t.Fatal(err)
	}
	values, err := mv.ValuesForPath("Div.Color")
	if len(values) != 1 {
		t.Fatal("didn't add the new key")
	}
	if values[0] != "blue" {
		t.Fatal("value is changed")
	}
	values, err = mv.ValuesForPath("Div.Colour")
	if len(values) > 0 {
		t.Fatal("didn't removed the old key")
	}

	err = mv.RenameKey("not.existing.path", "newname")
	if err == nil {
		t.Fatal("should raise an error on a non existing path")
	}

	err = mv.RenameKey("Div.Color", "Width")
	if err == nil {
		t.Fatal("should raise an error if the newName already exists")
	}
}

func TestRenameKeyRejectsExistingTopLevelKeys(t *testing.T) {
	for _, test := range []struct {
		name  string
		value interface{}
	}{{"target", "original"}, {"empty", nil}, {"literal.dot", "original"}} {
		t.Run(test.name, func(t *testing.T) {
			m := Map{"source": "keep", test.name: test.value}
			if err := m.RenameKey("source", test.name); err == nil {
				t.Errorf("RenameKey accepted existing destination %q", test.name)
			}
			if got := m["source"]; got != "keep" {
				t.Errorf("source changed to %v", got)
			}
			if got, exists := m[test.name]; !exists || got != test.value {
				t.Errorf("destination = %v, present = %v; want %v, present", got, exists, test.value)
			}
		})
	}
}
