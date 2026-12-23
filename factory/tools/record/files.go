// card: C3-1, A27
package record

import (
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"strings"
)

// A local case or result file has a content witness, not a launch or an
// outward receipt. A document row has neither an item form nor an item hash.
func needsDigest(row Item) bool {
	return row.Empty == "" && (row.Section == "cases" || row.Section == "delivery" && row.Text("item") != "")
}

func fileShape(row Item) error {
	if row.Empty != "" || row.Section != "cases" && row.Section != "delivery" {
		return nil
	}
	if row.Text("path") == "" {
		return errors.New("name the file under this story")
	}
	if row.Section == "delivery" {
		if row.Text("target") != "person" || (row.Text("doc") == "") == (row.Text("item") == "") {
			return errors.New("local delivery needs target person and either doc or item")
		}
		if !needsDigest(row) && (row.Text("form") != "" || row.Text("sha256") != "") {
			return errors.New("a document row has no item form or hash")
		}
	}
	if !validForm(row.Text("form")) {
		return errors.New("use default or project form; no authenticated answer is available")
	}
	return nil
}

func validForm(value string) bool {
	place, ok := strings.CutPrefix(value, "project:")
	return value == "" || value == "default" || ok && present(place)
}

func (v validation) attachDigest(row *Item) error {
	if err := fileShape(*row); err != nil || !needsDigest(*row) {
		return err
	}
	content, err := v.s.ReadBounded(row.Text("path"), storyLimit)
	sum := Digest(content)
	if errors.Is(err, fs.ErrNotExist) && row.Section == "delivery" {
		sum = "none"
	} else if err != nil {
		return errors.New("save the file under this story, then add")
	}
	row.Fields = maps.Clone(row.Fields)
	row.Fields["sha256"] = sum
	return nil
}

func checkDigest(row Item) error {
	if err := fileShape(row); err != nil || !needsDigest(row) {
		return err
	}
	s := row.Text("sha256")
	if row.Section == "delivery" && s == "none" {
		return nil
	}
	if bytes, err := hex.DecodeString(s); err != nil || len(bytes) != 32 {
		return errors.New("expected a stored file sha256")
	}
	return nil
}
