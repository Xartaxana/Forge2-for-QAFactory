// card: C4-3, C3-1

package main

import (
	"encoding/json"
	"errors"
	"io"

	"factory/tools/local"
	"factory/tools/record"
)

func recordQuestion(s local.Store, a recordArgs, in io.Reader, out io.Writer) error {
	const capBytes = 1 << 20
	b, err := io.ReadAll(io.LimitReader(in, capBytes+1))
	var input struct {
		Text string `json:"text"`
	}
	if err != nil || len(b) > capBytes || local.DecodeJSON(b, &input) != nil {
		return errors.New("use one JSON object with a text field within 1 MiB")
	}
	if a.action == "answer-local" {
		return record.AnswerLocal(s, a.story, a.stage, a.id, input.Text)
	}
	id, err := record.AskLocal(s, a.story, a.stage, input.Text)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(out).Encode(id); err != nil {
		return errors.New("local question saved; use factory record load before retrying")
	}
	return nil
}
