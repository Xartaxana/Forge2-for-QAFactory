// card: C4-5, C4-13

package hostadapter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"time"
)

// Usage contains no chat text, tool arguments, filenames or host permissions.
// A missing count is unknown, not zero. ServerToolCalls is -1 when unknown.
type Usage struct {
	RequestID, SessionID, Model, Speed string
	At                                 time.Time
	Counts                             map[string]int64
	ServerToolCalls                    int64
	Incomplete                         string
}

// UsageSource covers only the supplied stream, not undiscovered sessions.
type UsageSource struct {
	Requests   []Usage
	Unread     int
	Duplicates int
	Incomplete string
}

const (
	lineBytes    = 16 << 20
	streamBytes  = 64 << 20
	requestLimit = 65536
)

// ReadUsage imports explicitly supplied sanitized JSONL. It never searches
// a machine for transcripts or treats a local import as a host probe.
func ReadUsage(in io.Reader) (UsageSource, error) {
	stream := &io.LimitedReader{R: in, N: streamBytes + 1}
	reader := bufio.NewReader(stream)
	index := map[string]int{}
	var result UsageSource
	for {
		line, err := usageLine(reader)
		if stream.N == 0 {
			return UsageSource{}, errors.New("usage import exceeds 64 MiB; provide a smaller sanitized export")
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return UsageSource{}, errors.New("cannot read usage; retry with a complete sanitized export")
		}
		if err := result.addLine(line, index); err != nil {
			return UsageSource{}, err
		}
	}
	if result.Unread > 0 {
		result.Incomplete = fmt.Sprintf("incomplete: %d unread lines", result.Unread)
	} else if len(result.Requests) == 0 {
		result.Incomplete = "unmeasured: no usage records"
	}
	return result, nil
}

func (s *UsageSource) addLine(line []byte, index map[string]int) error {
	request, valid := parseUsage(line)
	if !valid {
		s.Unread++
	}
	if request.RequestID == "" {
		return nil
	}
	// Check identity before dedupe so a repeated request cannot hide a
	// different session. Joining separate files belongs to the dashboard.
	if len(s.Requests) > 0 && request.SessionID != s.Requests[0].SessionID {
		return errors.New("multiple session IDs; import one sanitized session at a time")
	}
	s.keep(request, index)
	if len(s.Requests) > requestLimit {
		return errors.New("usage import exceeds 65536 requests; provide a smaller sanitized export")
	}
	return nil
}

// ReadSlice lets us discard a single oversized record and recover at the
// next newline. EOF without a newline is an uncommitted tail.
func usageLine(reader *bufio.Reader) ([]byte, error) {
	var line []byte
	oversized := false
	for {
		part, err := reader.ReadSlice('\n')
		if err == nil {
			part = part[:len(part)-1]
		}
		if len(line)+len(part) > lineBytes {
			oversized = true
			line = nil
		}
		if !oversized {
			line = append(line, part...)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, err
		}
	}
}

// A streaming update replaces, never adds to, a previous request. Keep
// the first on ties, including two records with no usable output count.
func (s *UsageSource) keep(v Usage, index map[string]int) {
	i, exists := index[v.RequestID]
	if !exists {
		index[v.RequestID] = len(s.Requests)
		s.Requests = append(s.Requests, v)
		return
	}
	s.Duplicates++
	old, known := s.Requests[i].Counts["out"]
	if n, ok := v.Counts["out"]; ok && (!known || n > old) {
		s.Requests[i] = v
	}
}
