package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

/*
CheckToolArgumentKeys examines one validated JSON value before a map decoder
can discard duplicate members. Distinct keys that differ only by case are
legal, but Go struct decoding can assign them to the same field in wire order.
*/
func CheckToolArgumentKeys(raw json.RawMessage) (caseAliases bool, err error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var visit func() error
	visit = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		if token != json.Delim('{') && token != json.Delim('[') {
			return nil
		}
		seen := make(map[string]bool)
		folded := make(map[string]bool)
		for decoder.More() {
			if token == json.Delim('{') {
				key, err := decoder.Token()
				if err != nil {
					return err
				}
				name := key.(string)
				if seen[name] {
					return fmt.Errorf("duplicate tool argument key %q", name)
				}
				seen[name] = true
				fold := strings.Map(foldArgumentRune, name)
				caseAliases = caseAliases || folded[fold]
				folded[fold] = true
			}
			if err := visit(); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	}
	err = visit()
	return caseAliases, err
}

/* foldArgumentRune selects the smallest rune in the same Unicode simple-fold class as encoding/json. */
func foldArgumentRune(r rune) rune {
	for {
		next := unicode.SimpleFold(r)
		if next <= r {
			return next
		}
		r = next
	}
}
