// card: C3-6, C4-5, C4-6, C4-8, C4-9, A8
package local

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Sanitized checks decoded preview text before byte comparisons. JSON
// decoding turns an unpaired UTF-16 escape into U+FFFD, indistinguishable
// from a literal replacement character.
func (s Store) Sanitized(values ...string) bool {
	for _, v := range values {
		if strings.ContainsRune(v, unicode.ReplacementChar) || s.Check(v) != nil {
			return false
		}
	}
	return true
}

var fieldName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// DecodeJSON reads one record with the lowercase field names of the local
// schemas. encoding/json alone accepts repeated keys and case aliases.
func DecodeJSON(data []byte, target any) error {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return errors.New("expected a JSON object")
	}
	if !utf8.Valid(data) {
		return errors.New("invalid UTF-8 in JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := jsonValue(dec, 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("expected one JSON object")
	}
	dec = json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(target)
}

func jsonValue(dec *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON nesting too deep")
	}
	token, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	if delim == '{' {
		return jsonObject(dec, depth+1)
	}
	if delim == '[' {
		return jsonArray(dec, depth+1)
	}
	return errors.New("unexpected JSON delimiter")
}

func jsonObject(dec *json.Decoder, depth int) error {
	seen := map[string]bool{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok || seen[key] || !fieldName.MatchString(key) {
			return errors.New("duplicate or invalid JSON key")
		}
		seen[key] = true
		if err = jsonValue(dec, depth); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

func jsonArray(dec *json.Decoder, depth int) error {
	for dec.More() {
		if err := jsonValue(dec, depth); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}
