package linetxt

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

const (
	CRLF            = "\r\n"
	LINE_HEADER     = "[LINE] "
	SAVED_AT_HEADER = "保存日時："
	SAVED_AT_LAYOUT = "2006/01/02 15:04"
	DATE_LAYOUT     = "2006/01/02"
	BLOCK_DELIMITER = "\r\n\r\n"
)

var (
	ErrInvalidMessageFormat   = errors.New("invalid message format")
	ErrInvalidTimestampFormat = errors.New("invalid timestamp format")
	ErrUnexpectedEOF          = errors.New("unexpected EOF")

	OpenQuote  = regexp.MustCompile(`^"+`)
	CloseQuote = regexp.MustCompile(`"+$`)
)

type TalkHistory struct {
	Title    string    `json:"title"`
	SavedAt  time.Time `json:"saved_at"`
	Messages []Message `json:"messages"`
}

func Parse(in io.Reader) (*TalkHistory, error) {
	scanner := bufio.NewScanner(in)
	var linetxt TalkHistory
	if scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, LINE_HEADER) {
			linetxt.Title = line[len(LINE_HEADER):]
		}
	}
	if scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, SAVED_AT_HEADER) {
			line = line[len(SAVED_AT_HEADER):]
			if t, err := time.ParseInLocation(SAVED_AT_LAYOUT, line, time.Local); err == nil {
				linetxt.SavedAt = t
			}
		}
	}
	if scanner.Scan() {
		if line := scanner.Text(); line != "" {
			return nil, fmt.Errorf("expected empty line after title and saved at, got: %s", line)
		}
	}
	for scanner.Scan() {
		msgs, ok, err := ParseBlock(scanner)
		if err != nil {
			return nil, err
		}
		linetxt.Messages = append(linetxt.Messages, msgs...)
		if !ok {
			break
		}
	}
	return &linetxt, nil
}

func ParseBlock(scanner *bufio.Scanner) ([]Message, bool, error) {
	var messages []Message
	t, err := ParseDate(scanner.Text())
	if err != nil {
		return nil, false, err
	}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		msg, err := ParseMessage(scanner, line, t)
		if err != nil {
			return nil, false, err
		}
		messages = append(messages, msg)
	}
	return messages, true, nil
}

type Message struct {
	Timestamp time.Time
	User      string
	Lines     []string
}

func ParseDate(line string) (time.Time, error) {
	i := strings.Index(line, "(")
	if i < 0 {
		return time.Time{}, fmt.Errorf("%w: %s", ErrInvalidTimestampFormat, line)
	}
	return time.ParseInLocation(DATE_LAYOUT, line[0:i], time.Local)
}

func ParseMessage(scanner *bufio.Scanner, line string, baseDate time.Time) (msg Message, err error) {
	parts := strings.SplitN(line, "\t", 3)
	if len(parts) < 3 {
		err = fmt.Errorf("%w: %s", ErrInvalidMessageFormat, line)
		return
	}
	msg.Timestamp, err = time.ParseInLocation("15:04", parts[0], time.Local)
	if err != nil {
		return
	}
	msg.Timestamp = time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), msg.Timestamp.Hour(), msg.Timestamp.Minute(), 0, 0, time.Local)
	msg.User = parts[1]
	lines, err := MultiLineText(scanner, parts[2])
	if err != nil {
		return
	}
	msg.Lines = lines
	return
}

func MultiLineText(scanner *bufio.Scanner, firstLine string) ([]string, error) {
	if m := OpenQuote.FindString(firstLine); len(m)%2 == 0 {
		return []string{strings.ReplaceAll(firstLine, "\"\"", "\"")}, nil
	}
	lines := []string{strings.Replace(firstLine[1:], "\"\"", "\"", -1)}
	for scanner.Scan() {
		line := scanner.Text()
		if m := CloseQuote.FindString(line); len(m)%2 == 1 {
			line = strings.ReplaceAll(line, "\"\"", "\"")
			return append(lines, line[:len(line)-1]), nil
		}
		line = strings.ReplaceAll(line, "\"\"", "\"")
		lines = append(lines, line)
	}
	return nil, ErrUnexpectedEOF
}
