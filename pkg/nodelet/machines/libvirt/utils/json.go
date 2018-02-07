/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
)

// MapToJson converts the specified map object to indented JSON.
// It panics in case if the map connot be converted.
func MapToJson(m map[string]interface{}) string {
	bs, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		log.Panicf("error marshalling json: %v", err)
	}
	return string(bs)
}

// MapToJson converts the specified map object to unindented JSON.
// It panics in case if the map connot be converted.
func MapToJsonUnindented(m map[string]interface{}) string {
	bs, err := json.Marshal(m)
	if err != nil {
		log.Panicf("error marshalling json: %v", err)
	}
	return string(bs)
}

func ReadJson(filename string, v interface{}) error {
	content, err := ioutil.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("error reading json file %q: %v", filename, err)
	}

	if err := json.Unmarshal(content, v); err != nil {
		return fmt.Errorf("failed to parse json file %q: %v", filename, err)
	}

	return nil
}

func WriteJson(filename string, v interface{}, perm os.FileMode) error {
	content, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("couldn't marshal the data to JSON for %q: %v", filename, err)
	}
	if err := ioutil.WriteFile(filename, content, perm); err != nil {
		return fmt.Errorf("error writing JSON data file %q: %v", filename, err)
	}
	return nil
}
